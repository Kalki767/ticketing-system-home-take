package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ticketing/domain"
	"ticketing/infrastructure/database"
	"ticketing/shared"
)

const userColumns = `id, email, password_hash, full_name, role, status, created_at`

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, u *domain.User) error {
	err := database.Executor(ctx, r.pool).QueryRow(ctx,
		`INSERT INTO users (email, password_hash, full_name, role, status)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at`,
		u.Email, u.PasswordHash, u.FullName, u.Role, u.Status,
	).Scan(&u.ID, &u.CreatedAt)
	if isUniqueViolation(err) {
		return shared.Conflict("email is already registered")
	}
	return err
}

func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return scanUser(database.Executor(ctx, r.pool).QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE id = $1`, id))
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	return scanUser(database.Executor(ctx, r.pool).QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE email = $1`, email))
}

func scanUser(row pgx.Row) (*domain.User, error) {
	var u domain.User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.Role, &u.Status, &u.CreatedAt)
	if isNoRows(err) {
		return nil, shared.NotFound("user not found")
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.UserStatus) error {
	return r.exec(ctx, `UPDATE users SET status = $2 WHERE id = $1`, id, status)
}

func (r *UserRepository) UpdateName(ctx context.Context, id uuid.UUID, fullName string) error {
	return r.exec(ctx, `UPDATE users SET full_name = $2 WHERE id = $1`, id, fullName)
}

func (r *UserRepository) exec(ctx context.Context, sql string, args ...any) error {
	tag, err := database.Executor(ctx, r.pool).Exec(ctx, sql, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return shared.NotFound("user not found")
	}
	return nil
}
