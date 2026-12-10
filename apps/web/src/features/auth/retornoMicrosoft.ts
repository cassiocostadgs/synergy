/**
 * Volta do login da Microsoft dentro do popup.
 *
 * A Microsoft devolve a pessoa ao redirect URI (a raiz do app) DENTRO do popup,
 * com a resposta no endereço (`#code=…&state=…`). Desde a versão 4 do MSAL, a
 * janela principal não lê mais o endereço do popup: quem está no popup precisa
 * entregar a resposta a ela, chamando `broadcastResponseToMainFrame`. Sem isso
 * o popup apenas carregava o app de novo e a janela principal esperava para
 * sempre — o login nunca terminava.
 *
 * Por isso o `main.tsx` pergunta, antes de montar o app, se esta janela é a
 * volta da Microsoft. Sendo, ela só repassa a resposta (o MSAL fecha o popup) e
 * não renderiza tela nenhuma. Manter o redirect URI na raiz evita mexer no app
 * registration do Entra.
 */

/** O endereço traz uma resposta de autorização (sucesso ou erro) com `state`? */
export function ehRetornoDaMicrosoft(): boolean {
  const partes = [window.location.hash.replace(/^#/, ''), window.location.search.replace(/^\?/, '')]
  return partes.some((parte) => {
    const params = new URLSearchParams(parte)
    return params.has('state') && (params.has('code') || params.has('error'))
  })
}

/** Entrega a resposta à janela que abriu o popup. */
export async function devolverRespostaAoLogin(): Promise<void> {
  const { broadcastResponseToMainFrame } = await import('@azure/msal-browser/redirect-bridge')
  try {
    await broadcastResponseToMainFrame()
  } catch {
    // Resposta ilegível ou janela principal fechada: não há o que entregar.
    // Volta para o login, em vez de deixar o popup em branco.
    window.location.replace('/login')
  }
}
