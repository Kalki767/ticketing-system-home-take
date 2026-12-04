package payout

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"ticketing/domain"
	"ticketing/shared"
)

type AccountInput struct {
	BankName      string
	AccountName   string
	AccountNumber string
}

type Service struct {
	payouts domain.PayoutRepository
	ledger  domain.LedgerRepository
	tx      domain.Transactor
}

func NewService(payouts domain.PayoutRepository, ledger domain.LedgerRepository, tx domain.Transactor) *Service {
	return &Service{payouts: payouts, ledger: ledger, tx: tx}
}

func (s *Service) CreateAccount(ctx context.Context, p domain.Principal, in AccountInput) (*domain.PayoutAccount, error) {
	account := &domain.PayoutAccount{
		OrganizerID:   p.UserID,
		BankName:      strings.TrimSpace(in.BankName),
		AccountName:   strings.TrimSpace(in.AccountName),
		AccountNumber: strings.TrimSpace(in.AccountNumber),
	}
	if err := s.payouts.CreateAccount(ctx, account); err != nil {
		return nil, err
	}
	return account, nil
}

func (s *Service) ListAccounts(ctx context.Context, p domain.Principal) ([]domain.PayoutAccount, error) {
	return s.payouts.ListAccounts(ctx, p.UserID)
}

// Request reserves part of the available balance; the organizer row lock serialises concurrent requests.
func (s *Service) Request(ctx context.Context, p domain.Principal, accountID uuid.UUID, amountCents int64) (*domain.PayoutRequest, error) {
	if amountCents <= 0 {
		return nil, shared.Invalid("amount must be greater than zero")
	}
	var created *domain.PayoutRequest
	err := s.tx.Run(ctx, func(ctx context.Context) error {
		account, err := s.payouts.FindAccount(ctx, accountID)
		if err != nil {
			return err
		}
		if account.OrganizerID != p.UserID {
			return shared.NotFound("payout account not found")
		}
		if err := s.payouts.LockOrganizer(ctx, p.UserID); err != nil {
			return err
		}
		summary, err := s.ledger.Summary(ctx, &p.UserID)
		if err != nil {
			return err
		}
		if available := summary.AvailableCents(); amountCents > available {
			return shared.Conflict(fmt.Sprintf("requested amount exceeds your available balance of %d cents", available))
		}
		created = &domain.PayoutRequest{OrganizerID: p.UserID, PayoutAccountID: accountID, AmountCents: amountCents}
		return s.payouts.CreateRequest(ctx, created)
	})
	if err != nil {
		return nil, err
	}
	return s.payouts.FindRequest(ctx, created.ID)
}

func (s *Service) ListOwn(ctx context.Context, p domain.Principal, status domain.PayoutStatus, page shared.Page) (shared.Paged[domain.PayoutRequest], error) {
	return s.payouts.ListRequests(ctx, domain.PayoutQuery{OrganizerID: &p.UserID, Status: status}, page)
}

func (s *Service) ListAll(ctx context.Context, status domain.PayoutStatus, page shared.Page) (shared.Paged[domain.PayoutRequest], error) {
	return s.payouts.ListRequests(ctx, domain.PayoutQuery{Status: status}, page)
}

// Approve settles the request once and debits the organizer's ledger in the same transaction.
func (s *Service) Approve(ctx context.Context, admin domain.Principal, id uuid.UUID, notes string) (*domain.PayoutRequest, error) {
	var approved *domain.PayoutRequest
	err := s.tx.Run(ctx, func(ctx context.Context) error {
		request, err := s.payouts.Review(ctx, id, domain.PayoutApproved, admin.UserID, strings.TrimSpace(notes))
		if err != nil {
			return err
		}
		approved = request
		return s.ledger.RecordPayout(ctx, request.OrganizerID, request.ID, request.AmountCents)
	})
	return approved, err
}

func (s *Service) Reject(ctx context.Context, admin domain.Principal, id uuid.UUID, notes string) (*domain.PayoutRequest, error) {
	return s.payouts.Review(ctx, id, domain.PayoutRejected, admin.UserID, strings.TrimSpace(notes))
}
