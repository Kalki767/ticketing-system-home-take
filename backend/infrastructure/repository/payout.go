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

const payoutRequestSelect = `
	SELECT r.id, r.organizer_id, COALESCE(p.organization_name, ''), r.payout_account_id, a.bank_name, right(a.account_number, 4),
	       r.amount_cents, r.status, r.admin_notes, r.reviewed_at, r.created_at
	FROM payout_requests r
	LEFT JOIN organizer_profiles p ON p.user_id = r.organizer_id
	JOIN payout_accounts a ON a.id = r.payout_account_id`

type PayoutRepository struct {
	pool *pgxpool.Pool
}

func NewPayoutRepository(pool *pgxpool.Pool) *PayoutRepository {
	return &PayoutRepository{pool: pool}
}

func (r *PayoutRepository) CreateAccount(ctx context.Context, a *domain.PayoutAccount) error {
	return database.Executor(ctx, r.pool).QueryRow(ctx,
		`INSERT INTO payout_accounts (organizer_id, bank_name, account_name, account_number)
		 VALUES ($1, $2, $3, $4) RETURNING id, created_at`,
		a.OrganizerID, a.BankName, a.AccountName, a.AccountNumber,
	).Scan(&a.ID, &a.CreatedAt)
}

func (r *PayoutRepository) ListAccounts(ctx context.Context, organizerID uuid.UUID) ([]domain.PayoutAccount, error) {
	rows, err := database.Executor(ctx, r.pool).Query(ctx,
		`SELECT id, organizer_id, bank_name, account_name, account_number, created_at
		 FROM payout_accounts WHERE organizer_id = $1 ORDER BY created_at`, organizerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []domain.PayoutAccount
	for rows.Next() {
		a, err := scanPayoutAccount(rows)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, *a)
	}
	return accounts, rows.Err()
}

func (r *PayoutRepository) FindAccount(ctx context.Context, id uuid.UUID) (*domain.PayoutAccount, error) {
	a, err := scanPayoutAccount(database.Executor(ctx, r.pool).QueryRow(ctx,
		`SELECT id, organizer_id, bank_name, account_name, account_number, created_at
		 FROM payout_accounts WHERE id = $1`, id))
	if isNoRows(err) {
		return nil, shared.NotFound("payout account not found")
	}
	return a, err
}

func (r *PayoutRepository) LockOrganizer(ctx context.Context, organizerID uuid.UUID) error {
	var id uuid.UUID
	err := database.Executor(ctx, r.pool).QueryRow(ctx,
		`SELECT id FROM users WHERE id = $1 FOR UPDATE`, organizerID).Scan(&id)
	if isNoRows(err) {
		return shared.NotFound("organizer not found")
	}
	return err
}

func (r *PayoutRepository) CreateRequest(ctx context.Context, p *domain.PayoutRequest) error {
	return database.Executor(ctx, r.pool).QueryRow(ctx,
		`INSERT INTO payout_requests (organizer_id, payout_account_id, amount_cents)
		 VALUES ($1, $2, $3) RETURNING id, status, created_at`,
		p.OrganizerID, p.PayoutAccountID, p.AmountCents,
	).Scan(&p.ID, &p.Status, &p.CreatedAt)
}

func (r *PayoutRepository) FindRequest(ctx context.Context, id uuid.UUID) (*domain.PayoutRequest, error) {
	p, err := scanPayoutRequest(database.Executor(ctx, r.pool).QueryRow(ctx, payoutRequestSelect+` WHERE r.id = $1`, id))
	if isNoRows(err) {
		return nil, shared.NotFound("payout request not found")
	}
	return p, err
}

func (r *PayoutRepository) ListRequests(ctx context.Context, q domain.PayoutQuery, page shared.Page) (shared.Paged[domain.PayoutRequest], error) {
	db := database.Executor(ctx, r.pool)
	result := shared.Paged[domain.PayoutRequest]{Page: page}

	var f filter
	if q.OrganizerID != nil {
		f.add("r.organizer_id = ?", *q.OrganizerID)
	}
	if q.Status != "" {
		f.add("r.status = ?", q.Status)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM payout_requests r`+f.where(), f.args...).Scan(&result.Total); err != nil {
		return result, err
	}

	limitOffset := f.nextPlaceholders(2)
	rows, err := db.Query(ctx,
		payoutRequestSelect+f.where()+` ORDER BY r.created_at DESC, r.id LIMIT `+limitOffset[0]+` OFFSET `+limitOffset[1],
		append(f.args, page.Size, page.Offset())...)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		p, err := scanPayoutRequest(rows)
		if err != nil {
			return result, err
		}
		result.Items = append(result.Items, *p)
	}
	return result, rows.Err()
}

func (r *PayoutRepository) Review(ctx context.Context, id uuid.UUID, to domain.PayoutStatus, adminID uuid.UUID, notes string) (*domain.PayoutRequest, error) {
	db := database.Executor(ctx, r.pool)
	tag, err := db.Exec(ctx,
		`UPDATE payout_requests
		 SET status = $2, reviewed_by = $3, reviewed_at = now(), admin_notes = $4
		 WHERE id = $1 AND status = 'pending'`, id, to, adminID, notes)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		if _, err := r.FindRequest(ctx, id); err != nil {
			return nil, err
		}
		return nil, shared.Conflict("payout request has already been reviewed")
	}
	return r.FindRequest(ctx, id)
}

func scanPayoutAccount(row pgx.Row) (*domain.PayoutAccount, error) {
	var a domain.PayoutAccount
	err := row.Scan(&a.ID, &a.OrganizerID, &a.BankName, &a.AccountName, &a.AccountNumber, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func scanPayoutRequest(row pgx.Row) (*domain.PayoutRequest, error) {
	var p domain.PayoutRequest
	err := row.Scan(&p.ID, &p.OrganizerID, &p.OrganizationName, &p.PayoutAccountID, &p.BankName, &p.AccountLast4,
		&p.AmountCents, &p.Status, &p.AdminNotes, &p.ReviewedAt, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}
