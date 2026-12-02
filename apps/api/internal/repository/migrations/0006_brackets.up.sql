-- Brackets com registro (PRD seções 3.2.2 e 3.2.5). Muda a decisão de
-- 2026-09-09: o Brackets deixa de ser só de tela e passa a ser gravado, para
-- medir uso, guardar o histórico e alimentar o painel do gestor.

-- Opções e escolhas em JSON, ao contrário do Moving Motivators: a chave é um
-- registro histórico derivado das escolhas, e nada agrega por confronto em
-- SQL. O que o painel agrupa (tema e campeão) tem coluna própria.
CREATE TABLE bracket_sessions (
    id          uuid PRIMARY KEY,
    created_by  uuid NOT NULL REFERENCES users (id),
    tema        text NOT NULL,
    opcoes      jsonb NOT NULL,                  -- ordem da 1ª rodada, já embaralhada
    escolhas    jsonb NOT NULL DEFAULT '{}',     -- id da partida -> vencedor
    campeao     text,                            -- calculado no servidor
    vice        text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz,                     -- nulo = aberta ou abandonada

    -- Campeão e conclusão andam juntos: uma chave não pode estar concluída sem
    -- campeão, nem ter campeão sem estar concluída.
    CHECK ((campeao IS NULL) = (finished_at IS NULL))
);

-- Retomada após recarregar: "a última chave aberta de quem conduz".
CREATE INDEX bracket_sessions_aberta_idx
    ON bracket_sessions (created_by, updated_at DESC)
    WHERE finished_at IS NULL;

-- Uma chave pode valer para vários times do mesmo gestor.
CREATE TABLE bracket_session_teams (
    session_id uuid NOT NULL REFERENCES bracket_sessions (id) ON DELETE CASCADE,
    team_id    uuid NOT NULL REFERENCES teams (id) ON DELETE CASCADE,
    PRIMARY KEY (session_id, team_id)
);

CREATE INDEX bracket_session_teams_team_idx ON bracket_session_teams (team_id);
