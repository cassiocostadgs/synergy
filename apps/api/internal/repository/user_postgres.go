package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/db1group/synergy/apps/api/internal/domain"
)

// UserRepository implementa domain.UserRepository sobre o PostgreSQL.
type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// Create grava usuário e perfil na mesma transação: todo usuário nasce com um
// perfil de gamificação (XP 0 / nível 1).
func (r *UserRepository) Create(ctx context.Context, user *domain.User, profile *domain.Profile) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	status := user.Status
	if status == "" {
		status = domain.UserStatusActive
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO users (id, name, email, password_hash, role, status, created_at)
		VALUES ($1, $2, $3, $4, $5::user_role, $6::user_status, $7)`,
		user.ID, user.Name, user.Email, user.PasswordHash,
		string(user.Role), string(status), user.CreatedAt,
	); err != nil {
		return translate(err, "já existe um usuário com este e-mail")
	}

	if profile != nil {
		if _, err := tx.Exec(ctx, `
			INSERT INTO profiles (id, user_id, hobby, xp, level)
			VALUES ($1, $2, NULLIF($3, ''), $4, $5)`,
			profile.ID, profile.UserID, profile.Hobby, profile.XP, profile.Level,
		); err != nil {
			return translate(err, "já existe um perfil para este usuário")
		}
	}

	return tx.Commit(ctx)
}

func (r *UserRepository) UpdateName(ctx context.Context, userID uuid.UUID, name string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE users SET name = $2 WHERE id = $1`, userID, name)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.NotFound("usuário não encontrado")
	}
	return nil
}

func (r *UserRepository) UpdatePassword(ctx context.Context, userID uuid.UUID, passwordHash string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE users SET password_hash = $2 WHERE id = $1`, userID, passwordHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.NotFound("usuário não encontrado")
	}
	return nil
}

func (r *UserRepository) UpdateStatus(ctx context.Context, userID uuid.UUID, status domain.UserStatus) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE users SET status = $2::user_status WHERE id = $1`,
		userID, string(status),
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.NotFound("usuário não encontrado")
	}
	return nil
}

func (r *UserRepository) UpdateRole(ctx context.Context, userID uuid.UUID, role domain.Role) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE users SET role = $2::user_role WHERE id = $1`,
		userID, string(role),
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.NotFound("usuário não encontrado")
	}
	return nil
}

// LinkMicrosoftOID amarra o cadastro à conta do Entra ID.
//
// A restrição UNIQUE da coluna é o que impede dois usuários do Synergy de
// apontarem para a mesma pessoa no Entra; translate converte a violação em
// Conflict, para o caso de uso não ter que consultar antes de gravar.
func (r *UserRepository) LinkMicrosoftOID(ctx context.Context, userID uuid.UUID, oid string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE users SET microsoft_oid = $2 WHERE id = $1`,
		userID, oid,
	)
	if err != nil {
		return translate(err, "esta conta Microsoft já está vinculada a outro usuário")
	}
	if tag.RowsAffected() == 0 {
		return domain.NotFound("usuário não encontrado")
	}
	return nil
}

const userColumns = `id, name, email, password_hash, role::text, status::text, created_at,
	COALESCE(microsoft_oid, '')`

func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return r.queryUser(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, id)
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	return r.queryUser(ctx, `SELECT `+userColumns+` FROM users WHERE email = $1`, email)
}

func (r *UserRepository) FindByMicrosoftOID(ctx context.Context, oid string) (*domain.User, error) {
	// Guarda contra o oid vazio: sem ela, quem nunca entrou por SSO casaria com
	// qualquer token cujo claim viesse em branco.
	if oid == "" {
		return nil, domain.NotFound("usuário não encontrado")
	}
	return r.queryUser(ctx, `SELECT `+userColumns+` FROM users WHERE microsoft_oid = $1`, oid)
}

func (r *UserRepository) List(ctx context.Context) ([]domain.User, error) {
	// Ativos primeiro; inativos vão para o fim da lista.
	rows, err := r.pool.Query(ctx, `SELECT `+userColumns+` FROM users ORDER BY status, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []domain.User{}
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, *user)
	}
	return users, rows.Err()
}

func (r *UserRepository) queryUser(ctx context.Context, query string, args ...any) (*domain.User, error) {
	user, err := scanUser(r.pool.QueryRow(ctx, query, args...))
	if err != nil {
		return nil, translate(err, "conflito ao consultar usuário")
	}
	return user, nil
}

// scanner cobre tanto pgx.Row quanto pgx.Rows.
type scanner interface {
	Scan(dest ...any) error
}

func scanUser(row scanner) (*domain.User, error) {
	var (
		user   domain.User
		role   string
		status string
	)
	if err := row.Scan(
		&user.ID, &user.Name, &user.Email, &user.PasswordHash, &role, &status, &user.CreatedAt,
		&user.MicrosoftOID,
	); err != nil {
		return nil, err
	}
	user.Role = domain.Role(role)
	user.Status = domain.UserStatus(status)
	return &user, nil
}

// ProfileRepository implementa domain.ProfileRepository sobre o PostgreSQL.
type ProfileRepository struct {
	pool *pgxpool.Pool
}

func NewProfileRepository(pool *pgxpool.Pool) *ProfileRepository {
	return &ProfileRepository{pool: pool}
}

func (r *ProfileRepository) FindByUserID(ctx context.Context, userID uuid.UUID) (*domain.Profile, error) {
	var profile domain.Profile
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, COALESCE(hobby, ''),
		       COALESCE(favorite_song, ''), COALESCE(favorite_artist, ''), xp, level
		FROM profiles
		WHERE user_id = $1`, userID,
	).Scan(
		&profile.ID, &profile.UserID, &profile.Hobby,
		&profile.FavoriteSong, &profile.FavoriteArtist, &profile.XP, &profile.Level,
	)
	if err != nil {
		return nil, translate(err, "conflito ao consultar perfil")
	}
	return &profile, nil
}

// UpdatePersonalInfo grava os três campos do Personal Map de uma vez; string
// vazia vira NULL, para "não preenchido" ter uma representação só no banco.
func (r *ProfileRepository) UpdatePersonalInfo(ctx context.Context, userID uuid.UUID, info domain.PersonalInfo) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE profiles
		SET hobby           = NULLIF($2, ''),
		    favorite_song   = NULLIF($3, ''),
		    favorite_artist = NULLIF($4, '')
		WHERE user_id = $1`, userID, info.Hobby, info.FavoriteSong, info.FavoriteArtist)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.NotFound("perfil não encontrado")
	}
	return nil
}

// ListPersonalMap lê, numa consulta só, as pessoas ativas dos times pedidos.
//
// O LEFT JOIN em profiles mantém quem não tem perfil: a pessoa continua sendo
// do time e aparece como "ainda não contou".
func (r *ProfileRepository) ListPersonalMap(ctx context.Context, teamIDs []uuid.UUID) ([]domain.PersonalMapEntry, error) {
	entries := []domain.PersonalMapEntry{}
	if len(teamIDs) == 0 {
		return entries, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT tm.team_id, u.id, u.name,
		       COALESCE(p.hobby, ''), COALESCE(p.favorite_song, ''), COALESCE(p.favorite_artist, '')
		FROM team_members tm
		JOIN users u ON u.id = tm.user_id
		LEFT JOIN profiles p ON p.user_id = u.id
		WHERE tm.team_id = ANY($1)
		  AND u.status = 'ACTIVE'
		ORDER BY u.name, u.id`, teamIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var entry domain.PersonalMapEntry
		if err := rows.Scan(
			&entry.TeamID, &entry.UserID, &entry.UserName,
			&entry.Hobby, &entry.FavoriteSong, &entry.FavoriteArtist,
		); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}
