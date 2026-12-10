import { apiFetch } from '@/services/httpClient'

/**
 * SSO da Microsoft (Entra ID) — lado do navegador.
 *
 * O app está registrado no Entra como aplicativo Web, com client secret. Nesse
 * registro a Microsoft só entrega tokens a quem apresenta o secret, e o secret
 * fica na API. Por isso o navegador faz só a parte que lhe cabe:
 *
 *  1. leva a pessoa ao login da Microsoft (Authorization Code + PKCE), numa
 *     navegação normal da página;
 *  2. na volta, recebe o código no endereço (ver retornoMicrosoft.ts);
 *  3. entrega código + code_verifier à API, que troca o código pelo ID token,
 *     valida, confere o cadastro e devolve a sessão do Synergy.
 *
 * Tenant e client ID vêm da API (`GET /auth/config`), lidos das mesmas
 * MS_TENANT_ID/MS_CLIENT_ID que ela usa — uma fonte só, definida no ambiente,
 * sem depender do build. Não são segredo.
 */

interface ConfigMicrosoft {
  tenantId: string
  clientId: string
}

/** O que precisa sobreviver à ida até a Microsoft e à volta. */
interface LoginPendente {
  state: string
  codeVerifier: string
  redirectUri: string
  lembrar: boolean
}

/** Só o suficiente para identificar a pessoa: nada de acesso ao Graph. */
const ESCOPOS = 'openid profile email'
const CHAVE_PENDENTE = 'synergy.sso.pendente'

let configuracao: Promise<ConfigMicrosoft | null> | null = null

/** Configuração do SSO, buscada uma vez. `null` = SSO desligado no ambiente. */
function carregarConfig(): Promise<ConfigMicrosoft | null> {
  if (configuracao) return configuracao

  configuracao = apiFetch<{ microsoft: ConfigMicrosoft | null }>('/auth/config', { anonymous: true })
    .then((resposta) => resposta.microsoft)
    .catch(() => {
      // Falha de rede não pode travar a tela de login: sem SSO, sobra a senha.
      // E não fica memorizada — a próxima visita tenta de novo.
      configuracao = null
      return null
    })
  return configuracao
}

/** O ambiente tem SSO configurado? Decide se o botão aparece. */
export async function ssoMicrosoftDisponivel(): Promise<boolean> {
  return (await carregarConfig()) !== null
}

/** Texto aleatório em base64url — serve para state e code_verifier. */
function aleatorio(bytes = 32): string {
  return base64Url(crypto.getRandomValues(new Uint8Array(bytes)))
}

function base64Url(bytes: Uint8Array): string {
  let binario = ''
  bytes.forEach((byte) => {
    binario += String.fromCharCode(byte)
  })
  return btoa(binario).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
}

async function desafioPKCE(codeVerifier: string): Promise<string> {
  const hash = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(codeVerifier))
  return base64Url(new Uint8Array(hash))
}

/**
 * Leva a pessoa ao login da Microsoft. A página sai do Synergy e volta pela
 * raiz do app — o redirect URI cadastrado no Entra.
 *
 * `state` e `code_verifier` ficam no sessionStorage: sobrevivem à ida e volta
 * na mesma aba e somem ao fechá-la.
 */
export async function iniciarLoginMicrosoft(lembrar: boolean): Promise<void> {
  const config = await carregarConfig()
  if (!config) throw new Error('SSO da Microsoft não está configurado')

  const pendente: LoginPendente = {
    state: aleatorio(),
    codeVerifier: aleatorio(48),
    redirectUri: window.location.origin,
    lembrar,
  }
  sessionStorage.setItem(CHAVE_PENDENTE, JSON.stringify(pendente))

  const params = new URLSearchParams({
    client_id: config.clientId,
    response_type: 'code',
    response_mode: 'query',
    redirect_uri: pendente.redirectUri,
    scope: ESCOPOS,
    state: pendente.state,
    code_challenge: await desafioPKCE(pendente.codeVerifier),
    code_challenge_method: 'S256',
    prompt: 'select_account',
  })
  window.location.assign(
    `https://login.microsoftonline.com/${config.tenantId}/oauth2/v2.0/authorize?${params}`,
  )
}

/** Resposta da Microsoft já conferida, pronta para ir à API. */
export interface CodigoMicrosoft {
  code: string
  codeVerifier: string
  redirectUri: string
  lembrar: boolean
}

/**
 * Confere a volta da Microsoft contra o login iniciado nesta aba e consome o
 * registro dele — cada volta só pode ser usada uma vez.
 *
 * Lança Error com mensagem pronta para a tela quando a Microsoft devolveu erro
 * ou quando a volta não corresponde a um login iniciado aqui.
 */
export function conferirRetornoMicrosoft(retorno: URLSearchParams): CodigoMicrosoft {
  const bruto = sessionStorage.getItem(CHAVE_PENDENTE)
  sessionStorage.removeItem(CHAVE_PENDENTE)

  const erro = retorno.get('error')
  if (erro) {
    const descricao = retorno.get('error_description') ?? ''
    const codigo = /AADSTS\d+/.exec(descricao)?.[0] ?? erro
    throw new Error(`A Microsoft recusou o login (${codigo}).`)
  }

  const pendente = bruto ? (JSON.parse(bruto) as LoginPendente) : null
  const code = retorno.get('code')
  // State diferente = esta volta não é do login que esta aba iniciou (ou a aba
  // foi trocada no meio do caminho). Não se usa o código.
  if (!pendente || !code || retorno.get('state') !== pendente.state) {
    throw new Error('O login com a Microsoft expirou ou foi iniciado em outra aba. Tente de novo.')
  }

  return {
    code,
    codeVerifier: pendente.codeVerifier,
    redirectUri: pendente.redirectUri,
    lembrar: pendente.lembrar,
  }
}
