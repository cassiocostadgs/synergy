import { expect, test } from '@playwright/test'

import { ErroDaApi, api, autenticar, primeiroTimeQueGere } from '../../src/api'
import { USUARIOS } from '../../src/dados'

/**
 * Exportação para IA e tokens de API (PRD seção 3.5).
 *
 * Só leitura: nada aqui grava no banco. Gerar e revogar token deixa linha na
 * tabela, então o ciclo completo fica em web/com-residuo.
 */

async function statusDoErro(promessa: Promise<unknown>): Promise<number> {
  const erro = await promessa.catch((e: unknown) => e)
  expect(erro).toBeInstanceOf(ErroDaApi)
  return (erro as ErroDaApi).status
}

/** Campos de cada pessoa — e só eles: nada de senha, OID ou XP. */
const CAMPOS_DA_PESSOA = [
  'createdAt',
  'email',
  'favoriteArtist',
  'favoriteSong',
  'globalRole',
  'hobby',
  'id',
  'motivators',
  'name',
  'status',
  'teamRole',
]

test.describe('GET /export/teams', () => {
  test('a Gestora recebe os times que gere, com papel e contagem', async () => {
    const token = await autenticar(USUARIOS.gestora)

    const [exportacao, times] = await Promise.all([api.exportarTimes(token), api.listarTimes(token)])

    const geridos = times
      .filter((time) => time.status === 'ACTIVE' && time.myRole.startsWith('GESTOR'))
      .map((time) => time.id)
      .sort()
    expect(exportacao.teams.map((time) => time.id).sort()).toEqual(geridos)
    for (const time of exportacao.teams) {
      expect(time.myRole).toMatch(/^GESTOR/)
      expect(time.membersCount).toBeGreaterThan(0)
    }
    expect(Date.parse(exportacao.generatedAt)).not.toBeNaN()
  })

  test('quem é só colaboradora no time não o recebe', async () => {
    const token = await autenticar(USUARIOS.gestoraSemTime)
    const [exportacao, times] = await Promise.all([api.exportarTimes(token), api.listarTimes(token)])

    const soColaboradora = times.filter((time) => time.myRole === 'COLABORADOR').map((t) => t.id)
    for (const id of soColaboradora) {
      expect(exportacao.teams.map((time) => time.id)).not.toContain(id)
    }
  })

  test('o Colaborador recebe 403', async () => {
    const token = await autenticar(USUARIOS.colaborador)
    expect(await statusDoErro(api.exportarTimes(token))).toBe(403)
  })

  test('sem autenticação recebe 401', async () => {
    expect(await statusDoErro(api.chamar('/export/teams'))).toBe(401)
  })

  test('token de API inexistente recebe 401', async () => {
    const falso = 'syn_' + 'x'.repeat(43)
    expect(await statusDoErro(api.exportarTimes(falso))).toBe(401)
  })
})

test.describe('GET /export/teams/{id}/people', () => {
  test('traz todas as pessoas do time, sem credenciais', async () => {
    const token = await autenticar(USUARIOS.gestora)
    const time = await primeiroTimeQueGere(token)

    const [exportacao, membros] = await Promise.all([
      api.exportarPessoas(token, time.id),
      api.listarMembros(token, time.id),
    ])

    expect(exportacao.team.id).toBe(time.id)
    expect(exportacao.people.map((p) => p.id).sort()).toEqual(membros.map((m) => m.userId).sort())

    for (const pessoa of exportacao.people) {
      expect(Object.keys(pessoa).sort()).toEqual(CAMPOS_DA_PESSOA)
      expect(pessoa.motivators.top3.length).toBeLessThanOrEqual(3)
      if (!pessoa.motivators.answered) expect(pessoa.motivators.top3).toEqual([])
      for (const [indice, motivador] of pessoa.motivators.top3.entries()) {
        expect(motivador.position).toBe(indice + 1)
        expect(motivador.name).not.toBe('')
        expect(motivador.description).not.toBe('')
      }
    }

    // Nenhuma CHAVE com cara de credencial, em nenhum nível (só chaves: um
    // texto livre como hobby poderia conter "hash" sem problema algum).
    expect(JSON.stringify(exportacao)).not.toMatch(/"(password\w*|\w*hash|\w*oid|xp|level)":/i)
  })

  test('a Gestora não exporta time em que é só colaboradora', async () => {
    const token = await autenticar(USUARIOS.gestoraSemTime)
    const time = (await api.listarTimes(token)).find(
      (t) => t.status === 'ACTIVE' && t.myRole === 'COLABORADOR',
    )
    test.skip(!time, 'a gestora sem time não é colaboradora em nenhum time ativo')

    expect(await statusDoErro(api.exportarPessoas(token, time!.id))).toBe(403)
  })

  test('o Admin exporta qualquer time ativo', async () => {
    const token = await autenticar(USUARIOS.admin)
    const time = (await api.listarTimes(token)).find((t) => t.status === 'ACTIVE')
    test.skip(!time, 'não há time ativo')

    const exportacao = await api.exportarPessoas(token, time!.id)
    expect(exportacao.team.id).toBe(time!.id)
  })
})

test.describe('/me/api-tokens', () => {
  test('a Gestora lista os próprios tokens, sem segredo nem hash', async () => {
    const token = await autenticar(USUARIOS.gestora)

    const tokens = await api.listarTokensDeApi(token)

    for (const item of tokens) {
      expect(item.prefix.startsWith('syn_')).toBe(true)
      expect(item).not.toHaveProperty('token')
      expect(item).not.toHaveProperty('hash')
    }
  })

  test('o Colaborador recebe 403', async () => {
    const token = await autenticar(USUARIOS.colaborador)
    expect(await statusDoErro(api.listarTokensDeApi(token))).toBe(403)
  })
})
