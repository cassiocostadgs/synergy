import { expect, test } from '@playwright/test'

import { USUARIOS } from '../../src/dados'
import { entrarComo } from '../../src/sessao'
import { menuLateral, tituloDaPagina } from '../../src/telas'

/**
 * Conheça o Time — Personal Map (PRD seção 3.2.6).
 *
 * Nenhum teste aqui salva o perfil: gravar música ou banda mudaria o que os
 * colegas de demonstração veem. Quem grava é a API, coberta em
 * tests/api/personal-map.spec.ts.
 */

test.describe('Conheça o Time', () => {
  test('o Colaborador abre pelo menu e se encontra entre os cards', async ({ page }) => {
    await entrarComo(page, USUARIOS.colaborador)

    await menuLateral(page).getByRole('link', { name: /Conheça o Time/ }).click()

    await expect(page).toHaveURL(/\/conheca-o-time$/)
    await expect(tituloDaPagina(page)).toHaveText('Conheça o Time')
    await expect(page.getByText('(você)')).toBeVisible()
  })

  test('o perfil avisa que hobby, música e banda ficam visíveis para o time', async ({ page }) => {
    await entrarComo(page, USUARIOS.colaborador, '/perfil')

    await expect(page.getByLabel('Música preferida')).toBeVisible()
    await expect(page.getByLabel('Banda ou artista preferido')).toBeVisible()
    await expect(page.getByText(/visíveis para as pessoas dos seus times/i)).toBeVisible()
  })
})
