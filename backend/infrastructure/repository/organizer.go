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

const organizerSelect = `
	SELECT u.id, u.email, u.full_name, u.status, u.created_at, p.organization_name, p.phone
	FROM organizer_profiles p
	JOIN users u ON u.id = p.user_id`

type OrganizerRepository struct {
	pool *pgxpool.Pool
}

func NewOrganizerRepository(pool *pgxpool.Pool) *OrganizerRepository {
	return &OrganizerRepository{pool: pool}
}

func (r *OrganizerRepository) Create(ctx context.Context, p *domain.OrganizerProfile) error {
	_, err := database.Executor(ctx, r.pool).Exec(ctx,
		`INSERT INTO organizer_profiles (user_id, organization_name, phone) VALUES ($1, $2, $3)`,
		p.UserID, p.OrganizationName, p.Phone)
	return err
}

func (r *OrganizerRepository) Find(ctx context.Context, userID uuid.UUID) (*domain.Organizer, error) {
	o, err := scanOrganizer(database.Executor(ctx, r.pool).QueryRow(ctx, organizerSelect+` WHERE u.id = $1`, userID))
	if isNoRows(err) {
		return nil, shared.NotFound("organizer not found")
	}
	return o, err
}

func (r *OrganizerRepository) List(ctx context.Context, status domain.UserStatus, page shared.Page) (shared.Paged[domain.Organizer], error) {
	db := database.Executor(ctx, r.pool)
	result := shared.Paged[domain.Organizer]{Page: page}
	filter := ` WHERE ($1 = '' OR u.status::text = $1)`

	if err := db.QueryRow(ctx,
		`SELECT count(*) FROM organizer_profiles p JOIN users u ON u.id = p.user_id`+filter, string(status),
	).Scan(&result.Total); err != nil {
		return result, err
	}

	rows, err := db.Query(ctx,
		organizerSelect+filter+` ORDER BY u.created_at DESC LIMIT $2 OFFSET $3`,
		string(status), page.Size, page.Offset())
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		o, err := scanOrganizer(rows)
		if err != nil {
			return result, err
		}
		result.Items = append(result.Items, *o)
	}
	return result, rows.Err()
}

func (r *OrganizerRepository) UpdateProfile(ctx context.Context, p *domain.OrganizerProfile) error {
	tag, err := database.Executor(ctx, r.pool).Exec(ctx,
		`UPDATE organizer_profiles SET organization_name = $2, phone = $3 WHERE user_id = $1`,
		p.UserID, p.OrganizationName, p.Phone)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return shared.NotFound("organizer not found")
	}
	return nil
}

func scanOrganizer(row pgx.Row) (*domain.Organizer, error) {
	var o domain.Organizer
	err := row.Scan(&o.User.ID, &o.User.Email, &o.User.FullName, &o.User.Status, &o.User.CreatedAt,
		&o.Profile.OrganizationName, &o.Profile.Phone)
	if err != nil {
		return nil, err
	}
	o.User.Role = domain.RoleOrganizer
	o.Profile.UserID = o.User.ID
	return &o, nil
}
