import { useEffect, useMemo, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { Link } from 'react-router-dom'

import { Button, Card, ErrorBanner, Icon, Input, PageHeader, Spinner, cx } from '@/components/ui'
import { useAuth } from '@/features/auth/hooks/useAuth'
import { bracketsApi, type BracketSession } from '@/features/brackets/api/bracketsApi'
import {
  MAX_CARACTERES,
  MAX_PARTICIPANTES,
  MIN_PARTICIPANTES,
  campeao,
  derivarRodadas,
  embaralhar,
  montarSlots,
  partidasPendentes,
  tamanhoDaChave,
  validar,
} from '@/features/brackets/bracket'
import { Chave } from '@/features/brackets/ui/Chave'
import { useTeams } from '@/features/teams/hooks/useTeams'
import { ApiError } from '@/services/httpClient'
import { isTeamManager, type Team } from '@/types'

const MAX_TEMA = 60

const EXEMPLO = [
  'Matrix',
  'Cidade de Deus',
  'Interestelar',
  'O Poderoso Chefão',
  'Clube da Luta',
  'Bacurau',
].join('\n')

type Salvamento = 'ocioso' | 'salvando' | 'salvo' | 'erro'

/**
 * Brackets: dado um tema e até 16 opções, monta um chaveamento de eliminação
 * simples em que cada confronto é decidido com um clique, até sobrar o campeão.
 *
 * Para Gestor e Admin a chave é **registrada** (PRD seção 3.2.2): vinculada a
 * times que a pessoa gere, gravada a cada clique e retomada ao recarregar. É
 * isso que alimenta o painel. Para o Colaborador continua só de tela, como
 * nasceu — decisão de 2026-12-02.
 */
export function BracketsPage() {
  const { me } = useAuth()
  const podeRegistrar = me?.user.role === 'ADMIN' || me?.user.role === 'GESTOR'

  const [tema, setTema] = useState('')
  const [texto, setTexto] = useState(EXEMPLO)
  const [embaralharAntes, setEmbaralharAntes] = useState(true)

  // slots === null significa que ainda estamos na tela de configuração.
  const [slots, setSlots] = useState<(string | null)[] | null>(null)
  const [temaEmJogo, setTemaEmJogo] = useState('')
  const [escolhas, setEscolhas] = useState<Record<string, string>>({})
  const [erroAoCriar, setErroAoCriar] = useState<string | null>(null)

  // Registro: só existe para quem pode registrar.
  const [sessaoId, setSessaoId] = useState<string | null>(null)
  const [salvamento, setSalvamento] = useState<Salvamento>('ocioso')
  const [criando, setCriando] = useState(false)
  const [retomando, setRetomando] = useState(podeRegistrar)
  /*
   * Cada gravação leva um número; só a resposta da mais recente mexe no
   * indicador. Sem isso, cliques rápidos podiam terminar com "salvo" vindo de
   * uma requisição velha enquanto a última ainda falhava.
   */
  const ultimaGravacao = useRef(0)

  const { participantes, erro } = useMemo(() => validar(texto), [texto])

  const rodadas = useMemo(
    () => (slots ? derivarRodadas(slots, escolhas) : []),
    [slots, escolhas],
  )
  const vencedor = campeao(rodadas)
  const pendentes = partidasPendentes(rodadas)

  // Retoma a última chave aberta, para recarregar a página não perder o jogo.
  useEffect(() => {
    if (!podeRegistrar) return
    let cancelado = false
    bracketsApi
      .open()
      .then((aberta) => {
        if (cancelado || !aberta) return
        entrarNaChave(aberta)
      })
      .catch(() => {
        // Falhar a retomada não pode impedir de jogar: cai na configuração.
      })
      .finally(() => {
        if (!cancelado) setRetomando(false)
      })
    return () => {
      cancelado = true
    }
  }, [podeRegistrar])

  function entrarNaChave(sessao: BracketSession) {
    setSessaoId(sessao.id)
    setTemaEmJogo(sessao.theme)
    // As opções vêm na ordem já sorteada na criação: não se embaralha de novo.
    setSlots(montarSlots(sessao.options))
    setEscolhas(sessao.choices)
    setSalvamento('salvo')
  }

  async function gravar(id: string, proximas: Record<string, string>) {
    const numero = ++ultimaGravacao.current
    setSalvamento('salvando')
    try {
      await bracketsApi.saveChoices(id, proximas)
      if (numero === ultimaGravacao.current) setSalvamento('salvo')
    } catch {
      if (numero === ultimaGravacao.current) setSalvamento('erro')
    }
  }

  async function handleCriar(event: FormEvent, teamIds: string[]) {
    event.preventDefault()
    if (erro) {
      setErroAoCriar(erro)
      return
    }
    if (tema.trim() === '') {
      setErroAoCriar('Informe o tema da disputa.')
      return
    }
    if (podeRegistrar && teamIds.length === 0) {
      setErroAoCriar('Escolha ao menos um time para registrar a chave.')
      return
    }

    setErroAoCriar(null)
    const ordem = embaralharAntes ? embaralhar(participantes) : participantes

    if (!podeRegistrar) {
      setTemaEmJogo(tema.trim())
      setEscolhas({})
      setSlots(montarSlots(ordem))
      return
    }

    setCriando(true)
    try {
      entrarNaChave(await bracketsApi.create({ theme: tema.trim(), options: ordem, teamIds }))
    } catch (err) {
      setErroAoCriar(err instanceof ApiError ? err.message : 'Não foi possível criar a chave.')
    } finally {
      setCriando(false)
    }
  }

  function handleEscolher(partidaId: string, participante: string) {
    const proximas = { ...escolhas, [partidaId]: participante }
    setEscolhas(proximas)
    if (sessaoId) void gravar(sessaoId, proximas)
  }

  function handleRecomecar() {
    setEscolhas({})
    if (sessaoId) void gravar(sessaoId, {})
  }

  function handleNovaChave() {
    // A anterior fica no banco: se não terminou, conta como abandonada.
    setSlots(null)
    setSessaoId(null)
    setSalvamento('ocioso')
  }

  if (retomando) return <Spinner label="Procurando uma chave em andamento…" />

  if (slots) {
    return (
      <>
        <PageHeader
          title={temaEmJogo}
          subtitle={
            vencedor
              ? 'Disputa encerrada'
              : `${pendentes} ${pendentes === 1 ? 'confronto' : 'confrontos'} a decidir — clique no vencedor de cada um`
          }
          actions={
            <>
              <Button variant="ghost" icon="restart_alt" onClick={handleRecomecar}>
                Recomeçar
              </Button>
              <Button variant="ghost" icon="tune" onClick={handleNovaChave}>
                Nova chave
              </Button>
            </>
          }
        />

        {sessaoId ? (
          <IndicadorDeSalvamento
            estado={salvamento}
            onTentarDeNovo={() => void gravar(sessaoId, escolhas)}
          />
        ) : null}

        {/* aria-live: quem usa leitor de tela recebe o campeão sem ver a chave. */}
        <div aria-live="polite">
          {vencedor ? (
            <Card className="mb-6 border-primary/50 bg-primary-soft p-5 text-center shadow-glow-primary">
              <p className="text-[13px] font-semibold tracking-[0.18em] text-content-muted uppercase">
                Campeão
              </p>
              <p className="font-display mt-1 flex items-center justify-center gap-2 text-2xl font-bold text-primary">
                <Icon name="emoji_events" className="text-[26px]" />
                {vencedor}
              </p>
            </Card>
          ) : null}
        </div>

        <Card className="p-4 sm:p-6">
          <Chave rodadas={rodadas} onEscolher={handleEscolher} />
        </Card>
      </>
    )
  }

  const tamanho = participantes.length >= MIN_PARTICIPANTES ? tamanhoDaChave(participantes.length) : 0
  const byes = tamanho - participantes.length

  return (
    <>
      <PageHeader
        title="Brackets"
        subtitle="Informe um tema e as opções: o sistema monta o chaveamento e você decide cada confronto com um clique."
        actions={
          podeRegistrar ? (
            <Link
              to="/brackets/painel"
              className="flex items-center gap-2 rounded-lg border border-outline px-3 py-2 text-sm font-semibold text-content-muted transition-colors hover:bg-surface-container-high hover:text-content"
            >
              <Icon name="insights" className="text-[18px]" />
              Painel do Brackets
            </Link>
          ) : undefined
        }
      />

      <Card className="max-w-2xl p-6 sm:p-8">
        <FormularioDaChave
          podeRegistrar={podeRegistrar}
          isAdmin={me?.user.role === 'ADMIN'}
          onCriar={handleCriar}
        >
          <Input
            label="Tema da disputa"
            required
            maxLength={MAX_TEMA}
            value={tema}
            onChange={(event) => setTema(event.target.value)}
            placeholder="Melhor filme de todos os tempos"
          />

          <label className="block">
            <span className="mb-1.5 block text-xs font-semibold tracking-wide text-content-muted uppercase">
              Opções — uma por linha
            </span>
            <textarea
              value={texto}
              onChange={(event) => setTexto(event.target.value)}
              rows={10}
              spellCheck={false}
              className="w-full resize-y rounded-lg border border-outline bg-surface-dim px-3 py-2 text-sm text-content transition-shadow focus:border-primary focus:shadow-glow-primary focus:outline-none"
              placeholder={'Matrix\nCidade de Deus\nInterestelar'}
            />
          </label>

          <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-content-muted">
            <span>
              De {MIN_PARTICIPANTES} a {MAX_PARTICIPANTES} opções · até {MAX_CARACTERES} caracteres
              cada
            </span>
            <span className="rounded-full border border-outline bg-surface-container-high px-2.5 py-0.5 font-semibold">
              {participantes.length}{' '}
              {participantes.length === 1 ? 'opção' : 'opções'}
            </span>
          </div>

          <label className="flex cursor-pointer items-center gap-2.5 text-sm text-content-muted">
            <input
              type="checkbox"
              checked={embaralharAntes}
              onChange={(event) => setEmbaralharAntes(event.target.checked)}
              className="size-4 accent-primary"
            />
            Embaralhar os confrontos da primeira rodada
          </label>

          {/*
            Explica o bye antes de acontecer: com um número que não é potência
            de 2, alguém necessariamente passa direto.
          */}
          {!erro && tamanho > 0 ? (
            <p className="flex items-start gap-2 rounded-lg border border-outline bg-surface-dim px-3 py-2 text-xs text-content-muted">
              <Icon name="account_tree" className="text-[16px]" />
              <span>
                Chave de {tamanho} posições
                {byes > 0 ? (
                  <>
                    {' '}
                    — {byes} {byes === 1 ? 'opção passa' : 'opções passam'} direto na primeira
                    rodada, por não haver adversário
                  </>
                ) : (
                  ' — todas as opções se enfrentam desde a primeira rodada'
                )}
                . Serão {participantes.length - 1} confrontos até o campeão.
              </span>
            </p>
          ) : null}

          {erro ? <ErrorBanner message={erro} /> : null}
          {!erro && erroAoCriar ? <ErrorBanner message={erroAoCriar} /> : null}

          <div className="flex justify-end">
            <Button type="submit" icon="account_tree" disabled={criando}>
              {criando ? 'Criando…' : 'Criar chaveamento'}
            </Button>
          </div>
        </FormularioDaChave>
      </Card>
    </>
  )
}

/**
 * O formulário, com a escolha de times quando a chave é registrada.
 *
 * A seleção de times vive aqui, e não na página, para a lista de times só ser
 * buscada por quem de fato registra — o Colaborador nunca a vê.
 */
function FormularioDaChave({
  podeRegistrar,
  isAdmin,
  onCriar,
  children,
}: {
  podeRegistrar: boolean
  isAdmin: boolean
  onCriar: (event: FormEvent, teamIds: string[]) => void
  children: ReactNode
}) {
  return podeRegistrar ? (
    <FormularioComTimes isAdmin={isAdmin} onCriar={onCriar}>
      {children}
    </FormularioComTimes>
  ) : (
    <form onSubmit={(event) => onCriar(event, [])} className="space-y-5">
      {children}
    </form>
  )
}

function FormularioComTimes({
  isAdmin,
  onCriar,
  children,
}: {
  isAdmin: boolean
  onCriar: (event: FormEvent, teamIds: string[]) => void
  children: ReactNode
}) {
  const { teams, loading, error } = useTeams()
  // null = ainda não mexeu; vale o padrão calculado abaixo.
  const [marcados, setMarcados] = useState<string[] | null>(null)

  // A mesma regra da API: o Admin, todos os ativos; o Gestor, os ativos que gere.
  const geridos = teams.filter(
    (team: Team) => team.status === 'ACTIVE' && (isAdmin || isTeamManager(team.myRole)),
  )
  // Com um time só não há o que escolher: já vem marcado.
  const selecionados = marcados ?? (geridos.length === 1 ? [geridos[0].id] : [])
  const todos = geridos.length > 0 && selecionados.length === geridos.length

  function alternar(id: string) {
    setMarcados(
      selecionados.includes(id) ? selecionados.filter((item) => item !== id) : [...selecionados, id],
    )
  }

  return (
    <form onSubmit={(event) => onCriar(event, selecionados)} className="space-y-5">
      <fieldset className="space-y-2">
        <legend className="mb-1.5 text-xs font-semibold tracking-wide text-content-muted uppercase">
          Para quais times
        </legend>
        {loading ? <p className="text-sm text-content-muted">Carregando seus times…</p> : null}
        {error ? <ErrorBanner message={error} /> : null}
        {!loading && geridos.length === 0 ? (
          <p className="text-sm text-content-muted">
            Você não gere nenhum time ativo. A chave só pode ser registrada para times que você gere.
          </p>
        ) : null}

        {geridos.length > 1 ? (
          <label className="flex cursor-pointer items-center gap-2.5 text-sm font-semibold text-content">
            <input
              type="checkbox"
              checked={todos}
              onChange={() => setMarcados(todos ? [] : geridos.map((team) => team.id))}
              className="size-4 accent-primary"
            />
            Todos os meus times ({geridos.length})
          </label>
        ) : null}

        <div className={cx('flex flex-wrap gap-x-5 gap-y-2', geridos.length > 1 && 'pl-6')}>
          {geridos.map((team) => (
            <label key={team.id} className="flex cursor-pointer items-center gap-2.5 text-sm text-content-muted">
              <input
                type="checkbox"
                checked={selecionados.includes(team.id)}
                onChange={() => alternar(team.id)}
                className="size-4 accent-primary"
              />
              {team.name}
            </label>
          ))}
        </div>
        <p className="text-xs text-content-muted">
          A chave é gravada e aparece no painel destes times. O resultado fica no histórico.
        </p>
      </fieldset>

      {children}
    </form>
  )
}

/** Situação da gravação: discreta quando dá certo, com saída quando falha. */
function IndicadorDeSalvamento({
  estado,
  onTentarDeNovo,
}: {
  estado: Salvamento
  onTentarDeNovo: () => void
}) {
  if (estado === 'ocioso') return null

  if (estado === 'erro') {
    return (
      <div className="mb-4 flex flex-wrap items-center gap-3 rounded-lg border border-warning/40 bg-warning/10 px-3 py-2 text-sm text-warning">
        <Icon name="cloud_off" className="text-[18px]" />
        <span>A última escolha não foi gravada. O jogo continua; tente gravar de novo.</span>
        <button type="button" onClick={onTentarDeNovo} className="font-semibold underline-offset-2 hover:underline">
          Tentar de novo
        </button>
      </div>
    )
  }

  return (
    <p className="mb-4 flex items-center gap-1.5 text-xs text-content-muted" role="status">
      <Icon name={estado === 'salvando' ? 'sync' : 'cloud_done'} className="text-[16px]" />
      {estado === 'salvando' ? 'Gravando…' : 'Chave gravada'}
    </p>
  )
}
