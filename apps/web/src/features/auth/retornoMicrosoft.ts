/**
 * Volta do login da Microsoft.
 *
 * A Microsoft devolve a pessoa à raiz do app (o redirect URI cadastrado no
 * Entra) com a resposta no endereço: `?code=…&state=…`, ou `?error=…`.
 *
 * O `main.tsx` chama `guardarRetornoDaMicrosoft()` antes de montar o app: a
 * resposta sai do endereço (não fica no histórico nem em print de tela), vai
 * para a memória e a página segue para /login, onde a tela termina o login.
 */

let retornoGuardado: URLSearchParams | null = null

/** O endereço traz uma resposta de autorização (sucesso ou erro) com `state`? */
function ehRetornoDaMicrosoft(params: URLSearchParams): boolean {
  return params.has('state') && (params.has('code') || params.has('error'))
}

export function guardarRetornoDaMicrosoft(): void {
  const params = new URLSearchParams(window.location.search)
  if (!ehRetornoDaMicrosoft(params)) return

  retornoGuardado = params
  window.history.replaceState(null, '', '/login')
}

/** Entrega a resposta guardada uma única vez. */
export function consumirRetornoDaMicrosoft(): URLSearchParams | null {
  const retorno = retornoGuardado
  retornoGuardado = null
  return retorno
}
