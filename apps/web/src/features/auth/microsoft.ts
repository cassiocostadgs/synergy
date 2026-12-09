import type { PublicClientApplication } from '@azure/msal-browser'

import { apiFetch } from '@/services/httpClient'

/**
 * SSO da Microsoft (Entra ID) — lado do navegador.
 *
 * O MSAL cuida da dança do OAuth (Authorization Code + PKCE) e entrega o ID
 * token; quem decide se a pessoa entra é a API, que valida o token e confere se
 * existe cadastro no Synergy (PRD seção 3.4.4).
 *
 * Tenant e client ID vêm da API (`GET /auth/config`), lidos das mesmas
 * MS_TENANT_ID/MS_CLIENT_ID que ela usa para validar o token — uma fonte só,
 * definida no ambiente, sem depender do build. O portal de deploy não repassa
 * variáveis ao build, e foi por isso que o SSO nunca apareceu em produção.
 * Não são segredo: o navegador precisa deles para abrir o login.
 *
 * VITE_MS_TENANT_ID/VITE_MS_CLIENT_ID, se definidas no build, têm precedência —
 * ficam como atalho de desenvolvimento.
 */

interface ConfigMicrosoft {
  tenantId: string
  clientId: string
}

/** Só o suficiente para identificar a pessoa: nada de acesso ao Graph. */
const ESCOPOS = ['openid', 'profile', 'email']

let configuracao: Promise<ConfigMicrosoft | null> | null = null

/** Configuração do SSO, buscada uma vez. `null` = SSO desligado no ambiente. */
function carregarConfig(): Promise<ConfigMicrosoft | null> {
  if (configuracao) return configuracao

  const tenantDoBuild = import.meta.env.VITE_MS_TENANT_ID ?? ''
  const clientDoBuild = import.meta.env.VITE_MS_CLIENT_ID ?? ''
  if (tenantDoBuild && clientDoBuild) {
    configuracao = Promise.resolve({ tenantId: tenantDoBuild, clientId: clientDoBuild })
    return configuracao
  }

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

/** Erro do MSAL que representa desistência, não falha — não vira mensagem vermelha. */
export class LoginMicrosoftCancelado extends Error {
  constructor() {
    super('login com a Microsoft cancelado')
    this.name = 'LoginMicrosoftCancelado'
  }
}

let instancia: PublicClientApplication | null = null
let inicializacao: Promise<PublicClientApplication> | null = null
/** Guardado para o tratamento de erro consultar os códigos sem novo await. */
let msal: typeof import('@azure/msal-browser') | null = null

/**
 * Cria e inicializa o MSAL uma única vez.
 *
 * A biblioteca entra por `import()` dinâmico: ela pesa mais que todo o resto do
 * app somado, e só a tela de login precisa dela. Assim ela vira um chunk
 * separado, baixado quando a tela de login aparece — as outras páginas não
 * pagam esse custo.
 *
 * A promessa é memoizada porque `initialize()` precisa terminar antes de
 * qualquer chamada — e porque a tela de login dispara isso ao montar, para que
 * o clique no botão só chame `loginPopup`. Se o download e o `await` da
 * inicialização acontecessem dentro do clique, o navegador poderia tratar a
 * janela como popup não solicitado pelo usuário e bloqueá-la.
 */
export function prepararMicrosoft(): Promise<PublicClientApplication> {
  if (inicializacao) return inicializacao

  inicializacao = (async () => {
    const config = await carregarConfig()
    if (!config) {
      inicializacao = null
      throw new Error('SSO da Microsoft não está configurado')
    }

    msal = await import('@azure/msal-browser')

    const app = new msal.PublicClientApplication({
      auth: {
        clientId: config.clientId,
        authority: `https://login.microsoftonline.com/${config.tenantId}`,
        redirectUri: window.location.origin,
      },
      cache: {
        // sessionStorage: a sessão do MSAL morre com a aba. Quem decide se a
        // sessão do Synergy sobrevive é o "Manter sessão neste dispositivo",
        // que controla o armazenamento do NOSSO token.
        cacheLocation: 'sessionStorage',
      },
    })
    await app.initialize()
    instancia = app
    return app
  })()

  return inicializacao
}

/**
 * Abre o login da Microsoft e devolve o ID token.
 *
 * O cache é limpo em seguida, com ou sem sucesso: o Synergy não usa a sessão do
 * MSAL para nada depois deste ponto (a sessão é o nosso JWT). Sem limpar, uma
 * segunda tentativa reaproveitaria a conta em cache silenciosamente — o que
 * confunde justamente quem falhou por não ter cadastro e quer tentar com outra
 * conta.
 */
export async function obterIdTokenMicrosoft(): Promise<string> {
  const app = await prepararMicrosoft()

  try {
    const resultado = await app.loginPopup({ scopes: ESCOPOS, prompt: 'select_account' })
    if (!resultado.idToken) {
      throw new Error('a Microsoft não devolveu um ID token')
    }
    return resultado.idToken
  } catch (erro) {
    if (msal && erro instanceof msal.BrowserAuthError) {
      const { userCancelled, popupWindowError } = msal.BrowserAuthErrorCodes
      if (erro.errorCode === userCancelled || erro.errorCode === popupWindowError) {
        throw new LoginMicrosoftCancelado()
      }
    }
    throw erro
  } finally {
    await limparSessaoMicrosoft()
  }
}

/** Limpa o cache local do MSAL. Não encerra a sessão da pessoa na Microsoft. */
async function limparSessaoMicrosoft(): Promise<void> {
  try {
    await (instancia ?? (await prepararMicrosoft())).clearCache()
  } catch {
    // Falhar ao limpar o cache não deve derrubar um login que deu certo.
  }
}
