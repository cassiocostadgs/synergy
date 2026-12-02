import { expect, test } from '@playwright/test'

import { ErroDaApi, api, autenticar } from '../../src/api'
import { USUARIOS } from '../../src/dados'

/**
 * Personal Map — Conheça o Time (PRD seção 3.2.6).
 *
 * Só leitura: nada aqui grava no banco. Os times de demonstração são
 * descobertos em tempo de execução, como no resto da suíte.
 */

test.describe('GET /teams/{id}/personal-map', () => {
  test('o Colaborador vê as pessoas do próprio time, gestores incluídos', async () => {
    const token = await autenticar(USUARIOS.colaborador)
    const times = (await api.listarTimes(token)).filter((t) => t.status === 'ACTIVE')
    test.skip(times.length === 0, 'o colaborador de demonstração não está em nenhum time ativo')

    const [mapa, membros] = await Promise.all([
      api.personalMap(token, times[0].id),
      api.listarMembros(token, times[0].id),
    ])

    const ids = mapa.people.map((pessoa) => pessoa.userId)
    // Diferente do Radar: aqui o gestor também é do time.
    const gestores = membros.filter((membro) => membro.role.startsWith('GESTOR'))
    for (const gestor of gestores) expect(ids).toContain(gestor.userId)
    // Só pessoas do time — nenhuma de fora.
    const doTime = new Set(membros.map((membro) => membro.userId))
    for (const id of ids) expect(doTime.has(id)).toBe(true)
  })

  test('a resposta não expõe e-mail nem papel', async () => {
    const token = await autenticar(USUARIOS.colaborador)
    const times = (await api.listarTimes(token)).filter((t) => t.status === 'ACTIVE')
    test.skip(times.length === 0, 'o colaborador de demonstração não está em nenhum time ativo')

    const mapa = await api.personalMap(token, times[0].id)
    expect(mapa.people.length).toBeGreaterThan(0)

    for (const pessoa of mapa.people) {
      expect(Object.keys(pessoa).sort()).toEqual(
        ['favoriteArtist', 'favoriteSong', 'hobby', 'name', 'teams', 'userId'].sort(),
      )
    }
  })

  test('quem não é do time recebe 403', async () => {
    const tokenAdmin = await autenticar(USUARIOS.admin)
    const tokenColaborador = await autenticar(USUARIOS.colaborador)

    const todos = (await api.listarTimes(tokenAdmin)).filter((t) => t.status === 'ACTIVE')
    const meus = new Set((await api.listarTimes(tokenColaborador)).map((t) => t.id))
    const alheio = todos.find((time) => !meus.has(time.id))
    test.skip(!alheio, 'não há time ativo do qual o colaborador não participe')

    const erro = await api.personalMap(tokenColaborador, alheio!.id).catch((e: unknown) => e)
    expect(erro).toBeInstanceOf(ErroDaApi)
    expect((erro as ErroDaApi).status).toBe(403)
  })

  test('o Admin vê qualquer time ativo', async () => {
    const token = await autenticar(USUARIOS.admin)
    const time = (await api.listarTimes(token)).find((t) => t.status === 'ACTIVE')
    test.skip(!time, 'não há time ativo')

    const mapa = await api.personalMap(token, time!.id)
    expect(mapa.teams.map((t) => t.id)).toEqual([time!.id])
  })
})

test.describe('GET /teams/personal-map', () => {
  test('cada pessoa aparece uma vez, com os times em que está', async () => {
    const token = await autenticar(USUARIOS.gestoraSemTime)

    const mapa = await api.personalMapConsolidado(token)

    const ids = mapa.people.map((pessoa) => pessoa.userId)
    expect(new Set(ids).size).toBe(ids.length)

    const vistos = new Set(mapa.teams.map((t) => t.id))
    for (const pessoa of mapa.people) {
      expect(pessoa.teams.length).toBeGreaterThan(0)
      for (const time of pessoa.teams) expect(vistos.has(time.id)).toBe(true)
    }
  })

  test('traz só os times ativos de que a pessoa participa', async () => {
    const token = await autenticar(USUARIOS.colaborador)

    const [mapa, times] = await Promise.all([
      api.personalMapConsolidado(token),
      api.listarTimes(token),
    ])

    const ativos = times.filter((t) => t.status === 'ACTIVE').map((t) => t.id).sort()
    expect(mapa.teams.map((t) => t.id).sort()).toEqual(ativos)
  })
})
