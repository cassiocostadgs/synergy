import { expect, test } from '@playwright/test'

import { ErroDaApi, api, autenticar, primeiroTimeQueGere } from '../../src/api'
import { USUARIOS } from '../../src/dados'

/**
 * Brackets com registro e painel (PRD seções 3.2.2 e 3.2.5).
 *
 * Nenhum teste aqui GRAVA: todos os POST são recusados antes de chegar ao
 * banco (papel, time ou validação). O fluxo que grava de verdade está em
 * tests/web/com-residuo/brackets.spec.ts.
 */

async function statusDoErro(promessa: Promise<unknown>): Promise<number> {
  const erro = await promessa.catch((e: unknown) => e)
  expect(erro).toBeInstanceOf(ErroDaApi)
  return (erro as ErroDaApi).status
}

const CHAVE = { theme: 'Teste E2E', options: ['A', 'B'] }

test.describe('POST /brackets', () => {
  test('o Colaborador não registra chave', async () => {
    const token = await autenticar(USUARIOS.colaborador)
    const times = await api.listarTimes(token)

    expect(await statusDoErro(api.criarChave(token, { ...CHAVE, teamIds: times.map((t) => t.id) }))).toBe(403)
  })

  test('sem time, a chave é recusada', async () => {
    const token = await autenticar(USUARIOS.gestora)

    expect(await statusDoErro(api.criarChave(token, { ...CHAVE, teamIds: [] }))).toBe(400)
  })

  test('o Gestor não vincula time que só integra como colaborador', async () => {
    const token = await autenticar(USUARIOS.gestoraSemTime)
    const times = await api.listarTimes(token)
    const soIntegra = times.find((t) => t.status === 'ACTIVE' && !t.myRole.startsWith('GESTOR'))
    test.skip(!soIntegra, 'a gestora de demonstração não é colaboradora em nenhum time')

    expect(await statusDoErro(api.criarChave(token, { ...CHAVE, teamIds: [soIntegra!.id] }))).toBe(403)
  })

  test('opções repetidas são recusadas', async () => {
    const token = await autenticar(USUARIOS.gestora)
    const time = await primeiroTimeQueGere(token)

    expect(
      await statusDoErro(api.criarChave(token, { theme: 'Teste E2E', options: ['A', 'A'], teamIds: [time.id] })),
    ).toBe(400)
  })
})

test.describe('GET /brackets/open', () => {
  test('quem nunca registrou não tem chave aberta (204)', async () => {
    // O Colaborador nunca registra, então nunca tem chave aberta.
    const token = await autenticar(USUARIOS.colaborador)

    expect(await api.chaveAberta(token)).toBeUndefined()
  })
})

test.describe('GET /teams/{id}/brackets/dashboard', () => {
  test('o Colaborador não abre o painel', async () => {
    const token = await autenticar(USUARIOS.colaborador)

    expect(await statusDoErro(api.painelBracketsConsolidado(token))).toBe(403)
  })

  test('período desconhecido é recusado', async () => {
    const token = await autenticar(USUARIOS.gestora)
    const time = await primeiroTimeQueGere(token)

    expect(await statusDoErro(api.painelBrackets(token, time.id, '7'))).toBe(400)
  })

  test('os números do painel são coerentes entre si', async () => {
    const token = await autenticar(USUARIOS.gestora)
    const time = await primeiroTimeQueGere(token)

    const painel = await api.painelBrackets(token, time.id, '90')

    expect(painel.finished).toBeLessThanOrEqual(painel.total)
    if (painel.total > 0) {
      expect(painel.completionRate).toBeCloseTo(painel.finished / painel.total, 6)
    }
    // Toda chave do período cai em alguma semana do gráfico.
    expect(painel.weeks.reduce((soma, semana) => soma + semana.brackets, 0)).toBe(painel.total)
    expect(painel.history.length).toBeLessThanOrEqual(painel.total)
    // A nuvem respeita o mínimo de concluídas.
    expect(painel.cloudAvailable).toBe(painel.finished >= painel.cloudMinFinished)
    if (!painel.cloudAvailable) expect(painel.cloud).toHaveLength(0)
  })

  test('o consolidado não conta a mesma chave duas vezes', async () => {
    const token = await autenticar(USUARIOS.gestora)

    const consolidado = await api.painelBracketsConsolidado(token, 'all')
    const porTime = await Promise.all(consolidado.teams.map((t) => api.painelBrackets(token, t.id, 'all')))

    const ids = consolidado.history.map((item) => item.id)
    expect(new Set(ids).size).toBe(ids.length)
    // A soma por time é maior ou igual ao consolidado: chave de dois times
    // conta em cada um, mas uma vez só no conjunto.
    const somaPorTime = porTime.reduce((soma, painel) => soma + painel.total, 0)
    expect(somaPorTime).toBeGreaterThanOrEqual(consolidado.total)
  })
})
