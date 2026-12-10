/// <reference types="vite/client" />

/**
 * Variáveis de ambiente do front, todas resolvidas no build (ver README, seção
 * de deploy). Declaradas aqui para o TypeScript acusar erro de digitação no
 * nome — com a tipagem genérica do Vite, `VITE_API_ULR` compilaria e viraria
 * `undefined` em produção.
 */
interface ImportMetaEnv {
  /** URL base da API. Vazia = mesma origem do front. */
  readonly VITE_API_URL?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
