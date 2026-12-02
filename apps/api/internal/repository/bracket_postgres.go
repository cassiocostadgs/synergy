package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/db1group/synergy/apps/api/internal/domain"
)

// BracketRepository implementa domain.BracketRepository sobre o PostgreSQL.
type BracketRepository struct {
	pool *pgxpool.Pool
}

func NewBracketRepository(pool *pgxpool.Pool) *BracketRepository {
	return &BracketRepository{pool: pool}
}

// Create grava a chave e os times numa transação só: uma chave sem time não
// aparece em painel nenhum, e o registro perderia o propósito.
func (r *BracketRepository) Create(ctx context.Context, session *domain.BracketSession) error {
	opcoes, err := json.Marshal(session.Opcoes)
	if err != nil {
		return err
	}
	escolhas, err := json.Marshal(escolhasOuVazio(session.Escolhas))
	if err != nil {
		return err
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := tx.QueryRow(ctx, `
		INSERT INTO bracket_sessions (id, created_by, tema, opcoes, escolhas)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at, updated_at`,
		session.ID, session.CreatedBy, session.Tema, opcoes, escolhas,
	).Scan(&session.CreatedAt, &session.UpdatedAt); err != nil {
		return err
	}

	for _, teamID := range session.TeamIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO bracket_session_teams (session_id, team_id) VALUES ($1, $2)`,
			session.ID, teamID,
		); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// sessionColumns são as colunas lidas em toda consulta de chave. Os times vêm
// agregados num array para não exigir uma segunda ida ao banco.
const sessionColumns = `
	s.id, s.created_by, u.name, s.tema, s.opcoes, s.escolhas,
	COALESCE(s.campeao, ''), COALESCE(s.vice, ''),
	s.created_at, s.updated_at, s.finished_at,
	COALESCE(
		(SELECT array_agg(bt.team_id) FROM bracket_session_teams bt WHERE bt.session_id = s.id),
		'{}'
	)`

func (r *BracketRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.BracketSession, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT `+sessionColumns+`
		FROM bracket_sessions s
		JOIN users u ON u.id = s.created_by
		WHERE s.id = $1`, id)
	session, err := scanSession(row)
	if err != nil {
		return nil, translate(err, "conflito ao consultar a chave")
	}
	return session, nil
}

func (r *BracketRepository) FindOpenByCreator(ctx context.Context, userID uuid.UUID) (*domain.BracketSession, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT `+sessionColumns+`
		FROM bracket_sessions s
		JOIN users u ON u.id = s.created_by
		WHERE s.created_by = $1 AND s.finished_at IS NULL
		ORDER BY s.updated_at DESC
		LIMIT 1`, userID)
	session, err := scanSession(row)
	if err != nil {
		return nil, translate(err, "conflito ao consultar a chave")
	}
	return session, nil
}

func (r *BracketRepository) UpdateResult(ctx context.Context, session *domain.BracketSession) error {
	escolhas, err := json.Marshal(escolhasOuVazio(session.Escolhas))
	if err != nil {
		return err
	}

	tag, err := r.pool.Exec(ctx, `
		UPDATE bracket_sessions
		SET escolhas    = $2,
		    campeao     = NULLIF($3, ''),
		    vice        = NULLIF($4, ''),
		    finished_at = $5,
		    updated_at  = $6
		WHERE id = $1`,
		session.ID, escolhas, session.Campeao, session.Vice, session.FinishedAt, session.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.NotFound("chave não encontrada")
	}
	return nil
}

// ListByTeams usa EXISTS em vez de JOIN com os times: uma chave ligada a dois
// times pedidos viria duas vezes no JOIN, e o painel consolidado precisa
// contá-la uma vez só.
func (r *BracketRepository) ListByTeams(ctx context.Context, teamIDs []uuid.UUID, desde time.Time) ([]domain.BracketSession, error) {
	sessions := []domain.BracketSession{}
	if len(teamIDs) == 0 {
		return sessions, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT `+sessionColumns+`
		FROM bracket_sessions s
		JOIN users u ON u.id = s.created_by
		WHERE EXISTS (
			SELECT 1 FROM bracket_session_teams bt
			WHERE bt.session_id = s.id AND bt.team_id = ANY($1)
		)
		  AND s.created_at >= $2
		ORDER BY s.created_at DESC`, teamIDs, desde)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		session, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, *session)
	}
	return sessions, rows.Err()
}

func scanSession(row pgx.Row) (*domain.BracketSession, error) {
	var (
		session  domain.BracketSession
		opcoes   []byte
		escolhas []byte
	)
	if err := row.Scan(
		&session.ID, &session.CreatedBy, &session.CreatorName, &session.Tema, &opcoes, &escolhas,
		&session.Campeao, &session.Vice,
		&session.CreatedAt, &session.UpdatedAt, &session.FinishedAt,
		&session.TeamIDs,
	); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(opcoes, &session.Opcoes); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(escolhas, &session.Escolhas); err != nil {
		return nil, err
	}
	if session.Escolhas == nil {
		session.Escolhas = map[string]string{}
	}
	return &session, nil
}

// escolhasOuVazio garante "{}" em vez de "null" no JSON gravado.
func escolhasOuVazio(escolhas map[string]string) map[string]string {
	if escolhas == nil {
		return map[string]string{}
	}
	return escolhas
}
