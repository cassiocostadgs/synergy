import { useState, type FormEvent } from 'react'

import { Badge, Button, Card, Dialog, ErrorBanner, Icon, Input, Select, Spinner } from '@/components/ui'
import {
  apiTokensApi,
  VALIDADES_DE_TOKEN,
  type ApiToken,
  type ApiTokenCriado,
  type ValidadeDeToken,
} from '@/features/api-tokens/api/apiTokensApi'
import { useResource } from '@/hooks/useResource'
import { ApiError, apiUrl } from '@/services/httpClient'

/** Mesmo teto da API: acima disso ela recusa a criação. */
const MAX_TOKENS_ATIVOS = 5

function formatarData(iso: string): string {
  return new Date(iso).toLocaleDateString('pt-BR')
}

/** Botão que copia um texto e confirma por um instante. */
function BotaoCopiar({ texto, rotulo }: { texto: string; rotulo: string }) {
  const [copiado, setCopiado] = useState(false)

  async function copiar() {
    try {
      await navigator.clipboard.writeText(texto)
      setCopiado(true)
      setTimeout(() => setCopiado(false), 2000)
    } catch {
      // Sem permissão de área de transferência: o texto está visível para
      // copiar à mão, então não há o que avisar.
    }
  }

  return (
    <Button
      type="button"
      variant="ghost"
      icon={copiado ? 'check' : 'content_copy'}
      onClick={copiar}
      aria-label={rotulo}
    >
      {copiado ? 'Copiado' : 'Copiar'}
    </Button>
  )
}

/**
 * Tokens de API do Gestor e do Admin (PRD seção 3.5): dão a uma IA, ou outra
 * ferramenta, leitura em JSON dos times que a pessoa gere.
 *
 * O token só aparece uma vez, logo após a criação; a API guarda apenas o hash.
 */
export function ApiTokensCard() {
  const { data: tokens, loading, error, reload } = useResource(apiTokensApi.list)
  const [criado, setCriado] = useState<ApiTokenCriado | null>(null)
  const [revogando, setRevogando] = useState<ApiToken | null>(null)

  const ativos = tokens?.filter((token) => !token.expired).length ?? 0

  return (
    <Card className="p-6 sm:p-8">
      <h2 className="font-display flex items-center gap-2 text-lg font-bold text-content">
        <Icon name="key" className="text-secondary" />
        Tokens de API
      </h2>
      <p className="mt-1 text-sm text-content-muted">
        Dê a uma IA, ou a outra ferramenta, leitura em JSON dos times que você gere e das pessoas
        deles. O token só lê — não altera nada — e vale o que o seu acesso vale: se você deixar de
        gerir um time, ou seu acesso for inativado, ele perde o acesso junto.
      </p>

      <Enderecos />

      {criado ? <TokenRecemCriado criado={criado} onFechar={() => setCriado(null)} /> : null}

      <FormNovoToken
        bloqueado={ativos >= MAX_TOKENS_ATIVOS}
        onCriado={async (novo) => {
          setCriado(novo)
          await reload()
        }}
      />

      <hr className="my-6 border-outline" />

      {loading && !tokens ? <Spinner label="Carregando tokens…" /> : null}
      {error ? <ErrorBanner message={error} /> : null}
      {tokens ? <ListaDeTokens tokens={tokens} onRevogar={setRevogando} /> : null}

      <DialogoRevogar
        token={revogando}
        onFechar={() => setRevogando(null)}
        onRevogado={async () => {
          setRevogando(null)
          await reload()
        }}
      />
    </Card>
  )
}

/** Os dois endereços que a ferramenta vai chamar, prontos para copiar. */
function Enderecos() {
  const enderecos = [
    { rotulo: 'Meus times', url: apiUrl('/export/teams') },
    { rotulo: 'Pessoas de um time', url: apiUrl('/export/teams/{teamId}/people') },
  ]

  return (
    <div className="mt-4 space-y-2 rounded-lg border border-outline bg-surface-dim p-3 text-xs">
      <p className="text-content-muted">
        Envie o token no cabeçalho <code className="text-content">Authorization: Bearer syn_…</code>
      </p>
      {enderecos.map(({ rotulo, url }) => (
        <div key={url} className="flex flex-wrap items-center gap-2">
          <span className="w-32 shrink-0 font-semibold text-content-muted">{rotulo}</span>
          <code className="min-w-0 flex-1 break-all text-content">GET {url}</code>
          <BotaoCopiar texto={url} rotulo={`Copiar endereço: ${rotulo}`} />
        </div>
      ))}
    </div>
  )
}

function TokenRecemCriado({ criado, onFechar }: { criado: ApiTokenCriado; onFechar: () => void }) {
  return (
    <div
      role="status"
      className="mt-4 space-y-3 rounded-lg border border-warning/50 bg-warning/10 p-4 text-sm"
    >
      <p className="flex items-start gap-2 text-warning">
        <Icon name="warning" className="text-[18px]" />
        <span>
          <strong>Copie agora.</strong> Este token não será mostrado de novo — se perder, revogue e
          gere outro. Guarde-o como uma senha.
        </span>
      </p>
      <div className="flex flex-wrap items-center gap-2">
        <code
          data-testid="token-gerado"
          className="min-w-0 flex-1 rounded border border-outline bg-surface-dim px-2 py-1.5 break-all text-content"
        >
          {criado.token}
        </code>
        <BotaoCopiar texto={criado.token} rotulo="Copiar token" />
      </div>
      <div className="flex justify-end">
        <Button type="button" variant="ghost" onClick={onFechar}>
          Já copiei
        </Button>
      </div>
    </div>
  )
}

function FormNovoToken({
  bloqueado,
  onCriado,
}: {
  bloqueado: boolean
  onCriado: (criado: ApiTokenCriado) => Promise<void>
}) {
  const [nome, setNome] = useState('')
  const [validade, setValidade] = useState<ValidadeDeToken>(90)
  const [erro, setErro] = useState<string | null>(null)
  const [enviando, setEnviando] = useState(false)

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    setErro(null)
    setEnviando(true)
    try {
      const criado = await apiTokensApi.create(nome, validade)
      setNome('')
      await onCriado(criado)
    } catch (err) {
      setErro(err instanceof ApiError ? err.message : 'Não foi possível gerar o token')
    } finally {
      setEnviando(false)
    }
  }

  return (
    <form onSubmit={handleSubmit} className="mt-5 space-y-4">
      <div className="grid gap-4 sm:grid-cols-[1fr_10rem]">
        <Input
          label="Nome do token"
          required
          maxLength={60}
          value={nome}
          placeholder="Ex.: IA de 1:1s"
          hint="Para você reconhecer onde ele está sendo usado"
          onChange={(event) => setNome(event.target.value)}
        />
        <Select
          label="Validade"
          value={validade}
          onChange={(event) => setValidade(Number(event.target.value) as ValidadeDeToken)}
        >
          {VALIDADES_DE_TOKEN.map((dias) => (
            <option key={dias} value={dias}>
              {dias} dias
            </option>
          ))}
        </Select>
      </div>

      {erro ? <ErrorBanner message={erro} /> : null}

      <div className="flex flex-wrap items-center justify-end gap-3">
        {bloqueado ? (
          <p className="mr-auto text-xs text-content-muted">
            Limite de {MAX_TOKENS_ATIVOS} tokens ativos. Revogue um para gerar outro.
          </p>
        ) : null}
        <Button type="submit" icon="add" disabled={enviando || bloqueado}>
          {enviando ? 'Gerando…' : 'Gerar token'}
        </Button>
      </div>
    </form>
  )
}

function ListaDeTokens({
  tokens,
  onRevogar,
}: {
  tokens: ApiToken[]
  onRevogar: (token: ApiToken) => void
}) {
  if (tokens.length === 0) {
    return <p className="text-sm text-content-muted">Nenhum token gerado.</p>
  }

  return (
    <ul className="space-y-3" aria-label="Seus tokens de API">
      {tokens.map((token) => (
        <li
          key={token.id}
          className="flex flex-wrap items-center gap-3 rounded-lg border border-outline bg-surface-dim px-4 py-3"
        >
          <div className="min-w-0 flex-1">
            <p className="flex flex-wrap items-center gap-2 font-semibold text-content">
              <span className="truncate">{token.name}</span>
              {token.expired ? <Badge tone="warning">Expirado</Badge> : null}
            </p>
            <p className="mt-0.5 text-xs text-content-muted">
              <code>{token.prefix}…</code> · criado em {formatarData(token.createdAt)} ·{' '}
              {token.expired ? 'expirou' : 'expira'} em {formatarData(token.expiresAt)} ·{' '}
              {token.lastUsedAt ? `último uso em ${formatarData(token.lastUsedAt)}` : 'nunca usado'}
            </p>
          </div>
          <Button
            type="button"
            variant="ghost"
            icon="block"
            onClick={() => onRevogar(token)}
            aria-label={`Revogar o token ${token.name}`}
          >
            Revogar
          </Button>
        </li>
      ))}
    </ul>
  )
}

function DialogoRevogar({
  token,
  onFechar,
  onRevogado,
}: {
  token: ApiToken | null
  onFechar: () => void
  onRevogado: () => Promise<void>
}) {
  const [erro, setErro] = useState<string | null>(null)
  const [enviando, setEnviando] = useState(false)

  async function revogar() {
    if (!token) return
    setErro(null)
    setEnviando(true)
    try {
      await apiTokensApi.revoke(token.id)
      await onRevogado()
    } catch (err) {
      setErro(err instanceof ApiError ? err.message : 'Não foi possível revogar o token')
    } finally {
      setEnviando(false)
    }
  }

  function fechar() {
    setErro(null)
    onFechar()
  }

  return (
    <Dialog open={token !== null} title="Revogar token" onClose={fechar}>
      <p className="text-sm text-content-muted">
        O token <strong className="text-content">{token?.name}</strong> para de funcionar na hora.
        Quem o estiver usando receberá erro de autenticação. Não dá para desfazer.
      </p>
      {erro ? (
        <div className="mt-4">
          <ErrorBanner message={erro} />
        </div>
      ) : null}
      <div className="mt-6 flex justify-end gap-3">
        <Button type="button" variant="ghost" onClick={fechar}>
          Cancelar
        </Button>
        <Button type="button" variant="danger" icon="block" disabled={enviando} onClick={revogar}>
          {enviando ? 'Revogando…' : 'Revogar'}
        </Button>
      </div>
    </Dialog>
  )
}
