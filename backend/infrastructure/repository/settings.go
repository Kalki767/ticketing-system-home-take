package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"ticketing/infrastructure/database"
)

type SettingsRepository struct {
	pool *pgxpool.Pool
}

func NewSettingsRepository(pool *pgxpool.Pool) *SettingsRepository {
	return &SettingsRepository{pool: pool}
}

func (r *SettingsRepository) FeeBasisPoints(ctx context.Context) (int, error) {
	var bps int
	err := database.Executor(ctx, r.pool).QueryRow(ctx, `SELECT fee_basis_points FROM platform_settings`).Scan(&bps)
	return bps, err
}

func (r *SettingsRepository) SetFeeBasisPoints(ctx context.Context, basisPoints int) error {
	_, err := database.Executor(ctx, r.pool).Exec(ctx, `UPDATE platform_settings SET fee_basis_points = $1`, basisPoints)
	return err
}
