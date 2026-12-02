import { apiFetch } from '@/services/httpClient'

/** Chave registrada (PRD seção 3.2.2). */
export interface BracketSession {
  id: string
  theme: string
  /** Ordem da primeira rodada, já embaralhada na criação. */
  options: string[]
  /** Id da partida ("r0-p0") -> vencedor. Só as escolhas que ainda valem. */
  choices: Record<string, string>
  /** Calculado pelo servidor. Ausente enquanto a final não for decidida. */
  champion?: string
  runnerUp?: string
  teamIds: string[]
  createdBy: { id: string; name: string }
  createdAt: string
  updatedAt: string
  finishedAt?: string
}

export interface BracketSummary {
  id: string
  theme: string
  champion?: string
  runnerUp?: string
  teams: Array<{ id: string; name: string }>
  createdBy: { id: string; name: string }
  createdAt: string
  finishedAt?: string
}

export interface BracketRecurrence {
  text: string
  count: number
  lastAt: string
}

export type BracketPeriod = '30' | '90' | 'all'

/** Painel do Brackets (PRD seção 3.2.5). */
export interface BracketDashboard {
  teams: Array<{ id: string; name: string }>
  period: BracketPeriod
  total: number
  finished: number
  /** De 0 a 1. */
  completionRate: number
  averageDurationSeconds: number
  lastFinished: BracketSummary | null
  weeks: Array<{ start: string; brackets: number; finished: number }>
  cloudAvailable: boolean
  /** Quantas concluídas a nuvem exige — para o texto do estado vazio. */
  cloudMinFinished: number
  cloud: Array<{ word: string; count: number }>
  recurringChampions: BracketRecurrence[]
  recurringThemes: BracketRecurrence[]
  history: BracketSummary[]
}

export const bracketsApi = {
  /** Registra uma chave. Só Gestor (para times que gere) e Admin. */
  create: (input: { theme: string; options: string[]; teamIds: string[] }) =>
    apiFetch<BracketSession>('/brackets', { method: 'POST', body: input }),

  /** Última chave aberta de quem conduz; `undefined` quando não há (204). */
  open: () => apiFetch<BracketSession | undefined>('/brackets/open'),

  get: (id: string) => apiFetch<BracketSession>(`/brackets/${id}`),

  /** Substitui as escolhas; o servidor recalcula campeão e conclusão. */
  saveChoices: (id: string, choices: Record<string, string>) =>
    apiFetch<BracketSession>(`/brackets/${id}/choices`, { method: 'PUT', body: { choices } }),

  dashboard: (teamId: string, period: BracketPeriod) =>
    apiFetch<BracketDashboard>(`/teams/${teamId}/brackets/dashboard?period=${period}`),

  /** Todos os times que a pessoa gere; cada chave conta uma vez. */
  dashboardConsolidado: (period: BracketPeriod) =>
    apiFetch<BracketDashboard>(`/teams/brackets/dashboard?period=${period}`),
}
