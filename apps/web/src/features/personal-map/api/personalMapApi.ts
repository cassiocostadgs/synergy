import { apiFetch } from '@/services/httpClient'

export interface PersonalMapTeam {
  id: string
  name: string
}

/**
 * Card de uma pessoa no Personal Map. Sem e-mail nem papel: a resposta chega a
 * qualquer colega de time (PRD seção 3.2.6).
 */
export interface PersonalMapPerson {
  userId: string
  name: string
  hobby: string
  favoriteSong: string
  favoriteArtist: string
  /** Times em que a pessoa está, entre os que estão sendo vistos. */
  teams: PersonalMapTeam[]
}

export interface PersonalMap {
  teams: PersonalMapTeam[]
  people: PersonalMapPerson[]
}

export const personalMapApi = {
  /** Um time. Qualquer membro do time, com qualquer papel, e o Admin. */
  team: (teamId: string) => apiFetch<PersonalMap>(`/teams/${teamId}/personal-map`),

  /**
   * Todos os times ativos da pessoa (todos os ativos, para o Admin). Cada
   * pessoa vem uma vez, com a lista dos times em que está.
   */
  consolidado: () => apiFetch<PersonalMap>('/teams/personal-map'),
}
