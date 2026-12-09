import { apiFetch } from '@/services/httpClient'

/** Validades aceitas pela API, em dias. 90 é o padrão. */
export const VALIDADES_DE_TOKEN = [30, 90, 180] as const
export type ValidadeDeToken = (typeof VALIDADES_DE_TOKEN)[number]

/**
 * Token de API como a listagem o devolve: sem o segredo, só o prefixo para a
 * pessoa reconhecer qual é qual (PRD seção 3.5).
 */
export interface ApiToken {
  id: string
  name: string
  prefix: string
  createdAt: string
  expiresAt: string
  lastUsedAt?: string
  expired: boolean
}

/** Resposta da criação: a única que traz o token em texto. */
export interface ApiTokenCriado extends ApiToken {
  token: string
}

export const apiTokensApi = {
  list: () => apiFetch<ApiToken[]>('/me/api-tokens'),

  create: (name: string, validityDays: ValidadeDeToken) =>
    apiFetch<ApiTokenCriado>('/me/api-tokens', { method: 'POST', body: { name, validityDays } }),

  revoke: (id: string) => apiFetch<void>(`/me/api-tokens/${id}`, { method: 'DELETE' }),
}
