import { expect, test } from '@playwright/test'

import { api, primeiroTimeQueGere } from '../../../src/api'
import { USUARIOS } from '../../../src/dados'
import { entrarComo } from '../../../src/sessao'

/**
 * Brackets com registro, pela interface (PRD seção 3.2.2).
 *
 * ⚠️ DEIXA RESÍDUO NO BANCO: a chave fica gravada e entra no painel do time —
 * é justamente o que se quer provar. O tema leva o prefixo E2E para dar para
 * achar e limpar depois.
 */

test('a Gestora joga uma chave, recarrega no meio, retoma e vê o campeão no painel', async ({ page }) => {
  test.setTimeout(60_000)
  const tema = `E2E ${Date.now()}`

  const token = await entrarComo(page, USUARIOS.gestora, '/brackets')
  const time = await primeiroTimeQueGere(token)

  // Uma chave aberta de outra execução seria retomada: sai dela sem gravar.
  const novaChave = page.getByRole('button', { name: 'Nova chave' })
  if (await novaChave.isVisible()) await novaChave.click()

  await page.getByLabel('Tema da disputa').fill(tema)
  await page.getByLabel(/Opções/).fill('Alfa\nBeta\nGama')
  await page.getByLabel('Embaralhar os confrontos da primeira rodada').uncheck()

  // Com um time só ele já vem marcado; com vários, marca o da gestora.
  const caixa = page.getByRole('checkbox', { name: time.name, exact: true })
  if (!(await caixa.isChecked())) await caixa.check()

  await page.getByRole('button', { name: 'Criar chaveamento' }).click()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText(tema)

  // 3 opções sem embaralhar: Alfa passa direto, Beta × Gama decide a semifinal.
  await page.getByRole('button', { name: 'Beta' }).click()
  await expect(page.getByText('Chave gravada')).toBeVisible()

  // Recarregar não perde o jogo.
  await page.reload()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText(tema)
  await expect(page.getByText(/1 confronto a decidir/)).toBeVisible()

  await page.getByRole('button', { name: 'Alfa' }).last().click()
  await expect(page.getByText('Disputa encerrada')).toBeVisible()
  await expect(page.getByText('Chave gravada')).toBeVisible()

  // O campeão foi calculado no servidor e chegou ao painel.
  const painel = await api.painelBrackets(token, time.id, '30')
  const registrada = painel.history.find((item) => item.theme === tema)
  expect(registrada?.champion).toBe('Alfa')
  expect(painel.lastFinished?.theme).toBe(tema)
})
