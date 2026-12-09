import { expect, test } from '@playwright/test'

import { ErroDaApi, api } from '../../../src/api'
import { USUARIOS } from '../../../src/dados'
import { entrarComo } from '../../../src/sessao'

/**
 * Tokens de API, pela interface (PRD seção 3.5).
 *
 * ⚠️ DEIXA RESÍDUO NO BANCO: o token é revogado no fim, mas a linha fica na
 * tabela (revogado não é apagado). O nome leva o prefixo E2E para dar para
 * achar depois.
 */

const PREFIXO = 'E2E token'

test('a Gestora gera um token, a IA lê com ele, e revogar corta o acesso', async ({ page }) => {
  test.setTimeout(60_000)
  const nome = `${PREFIXO} ${Date.now()}`

  const sessao = await entrarComo(page, USUARIOS.gestora, '/perfil')

  // Sobra de uma execução que falhou no meio ocuparia o limite de 5 ativos.
  for (const sobra of await api.listarTokensDeApi(sessao)) {
    if (sobra.name.startsWith(PREFIXO)) await api.revogarTokenDeApi(sessao, sobra.id)
  }
  await page.reload()

  await page.getByLabel('Nome do token').fill(nome)
  await page.getByLabel('Validade').selectOption('30')
  await page.getByRole('button', { name: 'Gerar token' }).click()

  const segredo = (await page.getByTestId('token-gerado').textContent())?.trim() ?? ''
  expect(segredo).toMatch(/^syn_/)

  // A ferramenta externa chama a exportação só com o token.
  const exportacao = await api.exportarTimes(segredo)
  expect(exportacao.teams.length).toBeGreaterThan(0)

  // O token não abre nada fora da exportação — nem gera outros tokens.
  for (const chamada of [
    api.listarTimes(segredo),
    api.chamar('/me/api-tokens', { metodo: 'POST', corpo: { name: 'x' }, token: segredo }),
  ]) {
    const erro = await chamada.catch((e: unknown) => e)
    expect((erro as ErroDaApi).status).toBe(401)
  }

  // Depois de mostrado, some da tela; a lista só exibe o prefixo.
  await page.getByRole('button', { name: 'Já copiei' }).click()
  await expect(page.getByTestId('token-gerado')).toHaveCount(0)
  const lista = page.getByRole('list', { name: 'Seus tokens de API' })
  await expect(lista).toContainText(nome)
  await expect(lista).not.toContainText(segredo)

  await page.getByRole('button', { name: `Revogar o token ${nome}` }).click()
  // O botão da lista tem nome próprio ("Revogar o token …"); o exato é o de
  // confirmar, no diálogo.
  await page.getByRole('button', { name: 'Revogar', exact: true }).click()
  await expect(page.getByText(nome, { exact: true })).toHaveCount(0)

  const erro = await api.exportarTimes(segredo).catch((e: unknown) => e)
  expect((erro as ErroDaApi).status).toBe(401)
})
