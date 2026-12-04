package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"ticketing/domain"
	"ticketing/infrastructure/database"
	"ticketing/shared"
)

type StaffRepository struct {
	pool *pgxpool.Pool
}

func NewStaffRepository(pool *pgxpool.Pool) *StaffRepository {
	return &StaffRepository{pool: pool}
}

func (r *StaffRepository) Create(ctx context.Context, organizerID, userID uuid.UUID) error {
	_, err := database.Executor(ctx, r.pool).Exec(ctx,
		`INSERT INTO staff_accounts (user_id, organizer_id) VALUES ($1, $2)`, userID, organizerID)
	return err
}

func (r *StaffRepository) Find(ctx context.Context, userID uuid.UUID) (*domain.StaffAccount, error) {
	db := database.Executor(ctx, r.pool)
	var s domain.StaffAccount
	err := db.QueryRow(ctx,
		`SELECT u.id, u.email, u.full_name, u.role, u.status, u.created_at, s.organizer_id
		 FROM staff_accounts s JOIN users u ON u.id = s.user_id
		 WHERE s.user_id = $1`, userID,
	).Scan(&s.User.ID, &s.User.Email, &s.User.FullName, &s.User.Role, &s.User.Status, &s.User.CreatedAt, &s.OrganizerID)
	if isNoRows(err) {
		return nil, shared.NotFound("staff account not found")
	}
	if err != nil {
		return nil, err
	}
	assigned, err := r.assignments(ctx, []uuid.UUID{userID})
	s.EventIDs = assigned[userID]
	return &s, err
}

func (r *StaffRepository) List(ctx context.Context, organizerID uuid.UUID, role domain.Role, page shared.Page) (shared.Paged[domain.StaffAccount], error) {
	db := database.Executor(ctx, r.pool)
	result := shared.Paged[domain.StaffAccount]{Page: page}
	const from = ` FROM staff_accounts s JOIN users u ON u.id = s.user_id
		WHERE s.organizer_id = $1 AND ($2 = '' OR u.role::text = $2)`

	if err := db.QueryRow(ctx, `SELECT count(*)`+from, organizerID, string(role)).Scan(&result.Total); err != nil {
		return result, err
	}
	rows, err := db.Query(ctx,
		`SELECT u.id, u.email, u.full_name, u.role, u.status, u.created_at, s.organizer_id`+from+
			` ORDER BY u.created_at DESC LIMIT $3 OFFSET $4`,
		organizerID, string(role), page.Size, page.Offset())
	if err != nil {
		return result, err
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var s domain.StaffAccount
		if err := rows.Scan(&s.User.ID, &s.User.Email, &s.User.FullName, &s.User.Role, &s.User.Status, &s.User.CreatedAt, &s.OrganizerID); err != nil {
			return result, err
		}
		result.Items = append(result.Items, s)
		ids = append(ids, s.User.ID)
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	rows.Close()

	assigned, err := r.assignments(ctx, ids)
	if err != nil {
		return result, err
	}
	for i := range result.Items {
		result.Items[i].EventIDs = assigned[result.Items[i].User.ID]
	}
	return result, nil
}

func (r *StaffRepository) ReplaceAssignments(ctx context.Context, staffID, organizerID uuid.UUID, eventIDs []uuid.UUID) error {
	db := database.Executor(ctx, r.pool)
	if _, err := db.Exec(ctx,
		`DELETE FROM event_staff
		 WHERE user_id = $1 AND event_id IN (SELECT id FROM events WHERE organizer_id = $2)`,
		staffID, organizerID); err != nil {
		return err
	}
	for _, eventID := range eventIDs {
		if _, err := db.Exec(ctx,
			`INSERT INTO event_staff (event_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			eventID, staffID); err != nil {
			return err
		}
	}
	return nil
}

func (r *StaffRepository) IsAssigned(ctx context.Context, userID, eventID uuid.UUID) (bool, error) {
	var assigned bool
	err := database.Executor(ctx, r.pool).QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM event_staff WHERE user_id = $1 AND event_id = $2)`, userID, eventID,
	).Scan(&assigned)
	return assigned, err
}

func (r *StaffRepository) AssignedEvents(ctx context.Context, userID uuid.UUID) ([]domain.Event, error) {
	rows, err := database.Executor(ctx, r.pool).Query(ctx,
		`SELECT `+eventColumns+` FROM events
		 WHERE id IN (SELECT event_id FROM event_staff WHERE user_id = $1) AND status <> 'draft'
		 ORDER BY starts_at, id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		e, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, *e)
	}
	return events, rows.Err()
}

func (r *StaffRepository) assignments(ctx context.Context, staffIDs []uuid.UUID) (map[uuid.UUID][]uuid.UUID, error) {
	assigned := make(map[uuid.UUID][]uuid.UUID, len(staffIDs))
	if len(staffIDs) == 0 {
		return assigned, nil
	}
	rows, err := database.Executor(ctx, r.pool).Query(ctx,
		`SELECT user_id, event_id FROM event_staff WHERE user_id = ANY($1) ORDER BY event_id`, staffIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var userID, eventID uuid.UUID
		if err := rows.Scan(&userID, &eventID); err != nil {
			return nil, err
		}
		assigned[userID] = append(assigned[userID], eventID)
	}
	return assigned, rows.Err()
}
