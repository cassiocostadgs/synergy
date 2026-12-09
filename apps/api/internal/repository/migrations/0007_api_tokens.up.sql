-- Tokens de API para exportação (PRD seção 3.5): o Gestor e o Admin geram um
-- token somente leitura para uma ferramenta externa (IA, automação) buscar os
-- dados dos times que eles gerem.

CREATE TABLE api_tokens (
    id           uuid PRIMARY KEY,
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name         text NOT NULL,
    -- Começo do token ("syn_abcd1234"), para a pessoa reconhecer qual é qual.
    -- Não serve para autenticar: são poucos caracteres de um segredo longo.
    prefix       text NOT NULL,
    -- SHA-256 do token. O token em si nunca é gravado: um vazamento do banco
    -- não entrega credenciais utilizáveis.
    token_hash   bytea NOT NULL UNIQUE,
    created_at   timestamptz NOT NULL DEFAULT now(),
    expires_at   timestamptz NOT NULL,
    last_used_at timestamptz,
    revoked_at   timestamptz
);

CREATE INDEX api_tokens_user_idx ON api_tokens (user_id, created_at DESC);
