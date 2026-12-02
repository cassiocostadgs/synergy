import { useCallback, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'

import {
  Badge,
  Card,
  Dialog,
  EmptyState,
  ErrorBanner,
  Icon,
  KpiCard,
  PageHeader,
  Select,
  Spinner,
} from '@/components/ui'
import { useAuth } from '@/features/auth/hooks/useAuth'
import {
  bracketsApi,
  type BracketDashboard,
  type BracketPeriod,
  type BracketRecurrence,
  type BracketSession,
  type BracketSummary,
} from '@/features/brackets/api/bracketsApi'
import { derivarRodadas, montarSlots } from '@/features/brackets/bracket'
import { Chave } from '@/features/brackets/ui/Chave'
import { GraficoSemanal } from '@/features/brackets/ui/GraficoSemanal'
import { useTeams } from '@/features/teams/hooks/useTeams'
import { useResource } from '@/hooks/useResource'
import { isTeamManager } from '@/types'

/** Valor do seletor para "todos os meus times" — nenhum UUID o assume. */
const TODOS_OS_TIMES = 'consolidado'

const PERIODOS: Array<{ valor: BracketPeriod; rotulo: string }> = [
  { valor: '30', rotulo: 'Últimos 30 dias' },
  { valor: '90', rotulo: 'Últimos 90 dias' },
  { valor: 'all', rotulo: 'Todo o histórico' },
]

const dataHora = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'short' })
const data = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short' })

function formatarDuracao(segundos: number): string {
  if (segundos <= 0) return '—'
  if (segundos < 60) return `${segundos}s`
  const minutos = Math.round(segundos / 60)
  if (minutos < 60) return `${minutos} min`
  const horas = Math.floor(minutos / 60)
  const resto = minutos % 60
  return resto > 0 ? `${horas}h ${resto}min` : `${horas}h`
}

/**
 * Painel do Brackets (PRD seção 3.2.5): como cada time usa o Brackets e
 * sobre o que ele tem falado. Mesma regra de acesso do Radar — Admin e quem
 * gere o time.
 */
export function PainelBracketsPage() {
  const { me } = useAuth()
  const { teams, loading: carregandoTimes, error: erroTimes } = useTeams()
  const [escolhido, setTeamId] = useState('')
  const [periodo, setPeriodo] = useState<BracketPeriod>('90')
  const [abertaId, setAbertaId] = useState<string | null>(null)

  const isAdmin = me?.user.role === 'ADMIN'
  const geridos = useMemo(
    () => teams.filter((team) => team.status === 'ACTIVE' && (isAdmin || isTeamManager(team.myRole))),
    [teams, isAdmin],
  )
  const padrao = geridos.length > 1 ? TODOS_OS_TIMES : (geridos[0]?.id ?? '')
  const teamId = escolhido || padrao

  const buscar = useCallback(
    () =>
      teamId === TODOS_OS_TIMES
        ? bracketsApi.dashboardConsolidado(periodo)
        : bracketsApi.dashboard(teamId, periodo),
    [teamId, periodo],
  )
  const { data: painel, loading, error } = useResource<BracketDashboard>(buscar, teamId !== '')

  return (
    <>
      <PageHeader
        title="Painel do Brackets"
        subtitle="Quanto o time usa o Brackets e sobre o que ele tem falado"
        actions={
          geridos.length > 0 ? (
            <div className="flex flex-wrap items-end gap-3">
              {geridos.length > 1 ? (
                <div className="min-w-56">
                  <Select label="Time" value={teamId} onChange={(event) => setTeamId(event.target.value)}>
                    <option value={TODOS_OS_TIMES}>Todos os meus times ({geridos.length})</option>
                    {geridos.map((team) => (
                      <option key={team.id} value={team.id}>
                        {team.name}
                      </option>
                    ))}
                  </Select>
                </div>
              ) : null}
              <div className="min-w-48">
                <Select
                  label="Período"
                  value={periodo}
                  onChange={(event) => setPeriodo(event.target.value as BracketPeriod)}
                >
                  {PERIODOS.map((item) => (
                    <option key={item.valor} value={item.valor}>
                      {item.rotulo}
                    </option>
                  ))}
                </Select>
              </div>
            </div>
          ) : undefined
        }
      />

      {erroTimes ? <ErrorBanner message={erroTimes} /> : null}
      {error ? <ErrorBanner message={error} /> : null}
      {(carregandoTimes || loading) && !painel ? <Spinner label="Montando o painel…" /> : null}

      {!carregandoTimes && geridos.length === 0 ? (
        <Card>
          <EmptyState
            icon="lock"
            title="Você não gere nenhum time ativo"
            description="O painel do Brackets mostra as chaves registradas para os times que você gere, como Gestor Principal ou de Apoio."
          />
        </Card>
      ) : null}

      {painel ? <ConteudoDoPainel painel={painel} onAbrir={setAbertaId} /> : null}

      <ChaveEmLeitura id={abertaId} onFechar={() => setAbertaId(null)} />
    </>
  )
}

function ConteudoDoPainel({
  painel,
  onAbrir,
}: {
  painel: BracketDashboard
  onAbrir: (id: string) => void
}) {
  if (painel.total === 0) {
    return (
      <Card>
        <EmptyState
          icon="emoji_events"
          title="Nenhuma chave neste período"
          description="As chaves aparecem aqui depois de criadas no Brackets e vinculadas ao time."
          action={
            <Link to="/brackets" className="text-sm font-semibold text-primary underline-offset-2 hover:underline">
              Criar uma chave
            </Link>
          }
        />
      </Card>
    )
  }

  const ultima = painel.lastFinished

  return (
    <div className="space-y-4">
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <KpiCard label="Chaves jogadas" value={painel.total} icon="account_tree" />
        <KpiCard
          label="Concluídas"
          value={`${Math.round(painel.completionRate * 100)}%`}
          hint={`${painel.finished} de ${painel.total} chegaram ao campeão`}
          icon="flag"
          accent="secondary"
        />
        <KpiCard
          label="Último campeão"
          value={ultima?.champion ?? '—'}
          hint={ultima ? `${ultima.theme} · ${data.format(new Date(ultima.finishedAt!))}` : 'Nenhuma chave concluída'}
          icon="emoji_events"
        />
        <KpiCard
          label="Duração média"
          value={formatarDuracao(painel.averageDurationSeconds)}
          hint="Da criação ao campeão"
          icon="timer"
          accent="secondary"
        />
      </div>

      <div className="grid gap-4 xl:grid-cols-2">
        <Card className="p-5">
          <h2 className="font-display mb-3 font-bold text-content">Chaves por semana</h2>
          <GraficoSemanal semanas={painel.weeks} />
        </Card>

        <Card className="p-5">
          <h2 className="font-display mb-1 font-bold text-content">Sobre o que o time fala</h2>
          <p className="mb-4 text-xs text-content-muted">
            Palavras dos temas e dos campeões das chaves concluídas
          </p>
          <NuvemDePalavras painel={painel} />
        </Card>
      </div>

      <div className="grid gap-4 lg:grid-cols-2">
        <ListaDeRecorrencias
          titulo="Campeões recorrentes"
          descricao="Opções que venceram mais de uma chave"
          icone="military_tech"
          itens={painel.recurringChampions}
          vazio="Nenhum campeão venceu duas vezes ainda."
        />
        <ListaDeRecorrencias
          titulo="Assuntos que voltam"
          descricao="Temas jogados mais de uma vez"
          icone="replay"
          itens={painel.recurringThemes}
          vazio="Nenhum tema se repetiu ainda."
        />
      </div>

      <Historico itens={painel.history} total={painel.total} onAbrir={onAbrir} />
    </div>
  )
}

/**
 * Nuvem como lista com corpo de letra proporcional à frequência. Só tinta de
 * texto: tamanho e peso já carregam a magnitude, e cor por palavra seria
 * enfeite sem significado. A contagem vai no nome acessível de cada termo.
 */
function NuvemDePalavras({ painel }: { painel: BracketDashboard }) {
  if (!painel.cloudAvailable) {
    return (
      <p className="flex items-start gap-2 text-sm text-content-muted">
        <Icon name="cloud" className="text-[18px]" />
        A nuvem aparece a partir de {painel.cloudMinFinished} chaves concluídas no período — com menos
        que isso, ela retrataria uma conversa só. Por enquanto são {painel.finished}.
      </p>
    )
  }

  const maximo = Math.max(...painel.cloud.map((item) => item.count))
  return (
    <ul className="flex flex-wrap items-baseline gap-x-4 gap-y-2" aria-label="Palavras mais frequentes">
      {painel.cloud.map((item) => {
        const peso = Math.sqrt(item.count / maximo)
        return (
          <li
            key={item.word}
            title={`${item.count} ${item.count === 1 ? 'vez' : 'vezes'}`}
            aria-label={`${item.word}: ${item.count} ${item.count === 1 ? 'vez' : 'vezes'}`}
            className={peso > 0.75 ? 'font-bold text-content' : peso > 0.4 ? 'font-semibold text-content' : 'text-content-muted'}
            style={{ fontSize: `${0.8 + peso * 1.2}rem` }}
          >
            {item.word}
          </li>
        )
      })}
    </ul>
  )
}

function ListaDeRecorrencias({
  titulo,
  descricao,
  icone,
  itens,
  vazio,
}: {
  titulo: string
  descricao: string
  icone: string
  itens: BracketRecurrence[]
  vazio: string
}) {
  return (
    <Card className="p-5">
      <h2 className="font-display flex items-center gap-2 font-bold text-content">
        <Icon name={icone} className="text-[20px] text-content-muted" />
        {titulo}
      </h2>
      <p className="mb-3 text-xs text-content-muted">{descricao}</p>
      {itens.length === 0 ? (
        <p className="text-sm text-content-muted">{vazio}</p>
      ) : (
        <ol className="space-y-2">
          {itens.map((item) => (
            <li key={item.text} className="flex items-center gap-3 text-sm">
              <span className="min-w-0 flex-1 truncate text-content">{item.text}</span>
              <span className="text-xs text-content-muted">última em {data.format(new Date(item.lastAt))}</span>
              <Badge tone="primary">{item.count}×</Badge>
            </li>
          ))}
        </ol>
      )}
    </Card>
  )
}

function Historico({
  itens,
  total,
  onAbrir,
}: {
  itens: BracketSummary[]
  total: number
  onAbrir: (id: string) => void
}) {
  return (
    <Card className="p-5">
      <h2 className="font-display mb-3 font-bold text-content">Histórico</h2>
      <div className="overflow-x-auto">
        <table className="w-full min-w-[40rem] text-left text-sm">
          <thead className="text-xs tracking-wide text-content-muted uppercase">
            <tr className="border-b border-outline">
              <th className="py-2 pr-3 font-semibold">Quando</th>
              <th className="py-2 pr-3 font-semibold">Tema</th>
              <th className="py-2 pr-3 font-semibold">Campeão</th>
              <th className="py-2 pr-3 font-semibold">Vice</th>
              <th className="py-2 pr-3 font-semibold">Times</th>
              <th className="py-2 font-semibold">Conduzida por</th>
            </tr>
          </thead>
          <tbody>
            {itens.map((item) => (
              <tr key={item.id} className="border-b border-outline/50 hover:bg-surface-container-high/60">
                <td className="py-2 pr-3 whitespace-nowrap text-content-muted">
                  {dataHora.format(new Date(item.createdAt))}
                </td>
                <td className="py-2 pr-3">
                  <button
                    type="button"
                    onClick={() => onAbrir(item.id)}
                    className="text-left font-semibold text-content underline-offset-2 hover:text-primary hover:underline"
                  >
                    {item.theme}
                  </button>
                </td>
                <td className="py-2 pr-3">
                  {item.champion ? (
                    <span className="text-content">{item.champion}</span>
                  ) : (
                    <Badge>{item.finishedAt ? '—' : 'Não concluída'}</Badge>
                  )}
                </td>
                <td className="py-2 pr-3 text-content-muted">{item.runnerUp ?? '—'}</td>
                <td className="py-2 pr-3 text-content-muted">
                  {item.teams.map((team) => team.name).join(', ')}
                </td>
                <td className="py-2 text-content-muted">{item.createdBy.name}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {total > itens.length ? (
        <p className="mt-3 text-xs text-content-muted">
          Mostrando as {itens.length} mais recentes de {total} no período.
        </p>
      ) : null}
    </Card>
  )
}

/** A chave completa, só para olhar: nenhum confronto é clicável. */
function ChaveEmLeitura({ id, onFechar }: { id: string | null; onFechar: () => void }) {
  const buscar = useCallback(() => bracketsApi.get(id ?? ''), [id])
  const { data: sessao, loading, error } = useResource<BracketSession>(buscar, id !== null)

  return (
    <Dialog open={id !== null} title={sessao?.id === id ? sessao.theme : 'Chave'} onClose={onFechar} size="wide">
      {error ? <ErrorBanner message={error} /> : null}
      {loading || sessao?.id !== id ? (
        <Spinner />
      ) : sessao ? (
        <>
          <p className="mb-4 text-sm text-content-muted">
            Conduzida por {sessao.createdBy.name} em {dataHora.format(new Date(sessao.createdAt))}
            {sessao.champion ? (
              <>
                {' · '}campeão: <strong className="text-primary">{sessao.champion}</strong>
              </>
            ) : (
              ' · não concluída'
            )}
          </p>
          <Chave rodadas={derivarRodadas(montarSlots(sessao.options), sessao.choices)} />
        </>
      ) : null}
    </Dialog>
  )
}
