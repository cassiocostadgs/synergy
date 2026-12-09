package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/db1group/synergy/apps/api/internal/domain"
)

// ApiTokenRepository implementa domain.ApiTokenRepository sobre o PostgreSQL.
type ApiTokenRepository struct {
	pool *pgxpool.Pool
}

func NewApiTokenRepository(pool *pgxpool.Pool) *ApiTokenRepository {
	return &ApiTokenRepository{pool: pool}
}

const apiTokenColumns = `id, user_id, name, prefix, token_hash, created_at, expires_at, last_used_at, revoked_at`

func scanApiToken(row pgx.Row) (*domain.ApiToken, error) {
	var token domain.ApiToken
	if err := row.Scan(
		&token.ID, &token.UserID, &token.Name, &token.Prefix, &token.Hash,
		&token.CreatedAt, &token.ExpiresAt, &token.LastUsedAt, &token.RevokedAt,
	); err != nil {
		return nil, err
	}
	return &token, nil
}

func (r *ApiTokenRepository) Create(ctx context.Context, token *domain.ApiToken) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO api_tokens (id, user_id, name, prefix, token_hash, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at`,
		token.ID, token.UserID, token.Name, token.Prefix, token.Hash, token.ExpiresAt,
	).Scan(&token.CreatedAt)
}

func (r *ApiTokenRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.ApiToken, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+apiTokenColumns+`
		FROM api_tokens
		WHERE user_id = $1 AND revoked_at IS NULL
		ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tokens := []domain.ApiToken{}
	for rows.Next() {
		token, err := scanApiToken(rows)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, *token)
	}
	return tokens, rows.Err()
}

func (r *ApiTokenRepository) FindByHash(ctx context.Context, hash []byte) (*domain.ApiToken, error) {
	token, err := scanApiToken(r.pool.QueryRow(ctx,
		`SELECT `+apiTokenColumns+` FROM api_tokens WHERE token_hash = $1`, hash))
	if err != nil {
		return nil, translate(err, "conflito ao consultar o token")
	}
	return token, nil
}

func (r *ApiTokenRepository) Revoke(ctx context.Context, userID, tokenID uuid.UUID, agora time.Time) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE api_tokens SET revoked_at = $3
		WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL`,
		tokenID, userID, agora)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.NotFound("token não encontrado")
	}
	return nil
}

func (r *ApiTokenRepository) TouchLastUsed(ctx context.Context, tokenID uuid.UUID, agora time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE api_tokens SET last_used_at = $2 WHERE id = $1`, tokenID, agora)
	return err
}
