package tests

import (
	"net/http"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ticketing/domain"
	"ticketing/tests/testutil"
)

type balanceBody struct {
	Gross   int64 `json:"gross_cents"`
	Online  int64 `json:"online_sales_cents"`
	POS     int64 `json:"pos_sales_cents"`
	Fee     int64 `json:"platform_fee_cents"`
	Net     int64 `json:"net_cents"`
	PaidOut int64 `json:"paid_out_cents"`
	Pending int64 `json:"pending_payout_cents"`
	Avail   int64 `json:"available_cents"`
}

type payoutBody struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Amount int64  `json:"amount_cents"`
	Notes  string `json:"admin_notes"`
}

func balanceOf(t *testing.T, app *testutil.App, token string) balanceBody {
	t.Helper()
	res := app.Request(t, http.MethodGet, "/api/organizer/balance/", token, nil)
	require.Equal(t, http.StatusOK, res.Status)
	var b balanceBody
	res.Decode(&b)
	return b
}

func newPayoutAccount(t *testing.T, app *testutil.App, token string) string {
	t.Helper()
	res := app.Request(t, http.MethodPost, "/api/organizer/payout-accounts/", token, map[string]string{
		"bank_name": "Test Bank", "account_name": "Olive Events", "account_number": "1000123456789",
	})
	require.Equal(t, http.StatusCreated, res.Status)
	var a struct {
		ID     string `json:"id"`
		Masked string `json:"account_number_masked"`
	}
	res.Decode(&a)
	assert.Equal(t, "****6789", a.Masked)
	return a.ID
}

func requestPayout(t *testing.T, app *testutil.App, token, accountID string, amount int64) *testutil.Result {
	t.Helper()
	return app.Request(t, http.MethodPost, "/api/organizer/payouts/", token,
		map[string]any{"payout_account_id": accountID, "amount_cents": amount})
}

func mustRequestPayout(t *testing.T, app *testutil.App, token, accountID string, amount int64) payoutBody {
	t.Helper()
	res := requestPayout(t, app, token, accountID, amount)
	require.Equal(t, http.StatusCreated, res.Status)
	var p payoutBody
	res.Decode(&p)
	return p
}

func review(t *testing.T, app *testutil.App, token, payoutID, action string) *testutil.Result {
	t.Helper()
	return app.Request(t, http.MethodPost, "/api/admin/payouts/"+payoutID+"/"+action+"/", token, map[string]string{"notes": "checked"})
}

func ledgerRows(t *testing.T, where string, args ...any) int {
	t.Helper()
	var n int
	require.NoError(t, testPool.QueryRow(t.Context(), `SELECT count(*) FROM financial_transactions WHERE `+where, args...).Scan(&n))
	return n
}

func ledgerSum(t *testing.T, organizerID string) int64 {
	t.Helper()
	var sum int64
	require.NoError(t, testPool.QueryRow(t.Context(),
		`SELECT COALESCE(SUM(amount_cents), 0)::bigint FROM financial_transactions WHERE organizer_id = $1`, organizerID).Scan(&sum))
	return sum
}

func TestOnlineSaleCreditsOrganizerNetOfPlatformFee(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 10000, 10)
	attendee := app.Account(t, domain.RoleAttendee)

	paidBooking(t, app, attendee.Token, s, 2)

	b := balanceOf(t, app, s.organizer.Token)
	assert.Equal(t, balanceBody{Gross: 20000, Online: 20000, POS: 0, Fee: 1000, Net: 19000, Avail: 19000}, b)
}

func TestOnlyConfirmedPaymentsReachTheLedger(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 10000, 10)
	attendee := app.Account(t, domain.RoleAttendee)
	mustBook(t, app, attendee.Token, s, 1)
	failed := mustBook(t, app, attendee.Token, s, 1)
	simulate(t, app, attendee.Token, startPayment(t, app, attendee.Token, failed.ID), "failure")

	assert.Equal(t, balanceBody{}, balanceOf(t, app, s.organizer.Token))
	assert.Equal(t, 0, ledgerRows(t, "true"))
}

func TestPOSSalesAreSeparatedFromOnlineSales(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 10000, 10)
	token := assignedPOS(t, app, s, "pos@example.com")
	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, s, 1)
	posSell(t, app, token, s, 3)

	b := balanceOf(t, app, s.organizer.Token)

	assert.Equal(t, int64(10000), b.Online)
	assert.Equal(t, int64(30000), b.POS)
	assert.Equal(t, int64(40000), b.Gross)
	assert.Equal(t, int64(2000), b.Fee)
	assert.Equal(t, int64(38000), b.Avail)
}

func TestPlatformFeeRoundsHalfUpToTheCent(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 333, 10)

	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, s, 1)

	b := balanceOf(t, app, s.organizer.Token)
	assert.Equal(t, int64(17), b.Fee)
	assert.Equal(t, int64(316), b.Net)
}

func TestAdminFeeChangeAppliesOnlyToNewSales(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	admin := app.Account(t, domain.RoleAdmin)
	s := newSale(t, app, 10000, 10)
	attendee := app.Account(t, domain.RoleAttendee)
	paidBooking(t, app, attendee.Token, s, 1)

	res := app.Request(t, http.MethodPut, "/api/admin/settings/", admin.Token, map[string]int{"fee_basis_points": 1000})
	require.Equal(t, http.StatusOK, res.Status)
	paidBooking(t, app, attendee.Token, s, 1)

	assert.Equal(t, int64(1500), balanceOf(t, app, s.organizer.Token).Fee)
	assert.Equal(t, http.StatusBadRequest, app.Request(t, http.MethodPut, "/api/admin/settings/", admin.Token, map[string]int{"fee_basis_points": 10001}).Status)
	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodPut, "/api/admin/settings/", s.organizer.Token, map[string]int{"fee_basis_points": 0}).Status)
}

func TestLedgerMatchesBookingsAndPayments(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1250, 20)
	token := assignedPOS(t, app, s, "pos@example.com")
	attendee := app.Account(t, domain.RoleAttendee)
	paidBooking(t, app, attendee.Token, s, 3)
	paidBooking(t, app, attendee.Token, s, 2)
	posSell(t, app, token, s, 4)
	accountID := newPayoutAccount(t, app, s.organizer.Token)
	p := mustRequestPayout(t, app, s.organizer.Token, accountID, 5000)
	review(t, app, app.Account(t, domain.RoleAdmin).Token, p.ID, "approve")

	var confirmedTotal, paymentsTotal, saleRows, feeRows int64
	require.NoError(t, testPool.QueryRow(t.Context(), `SELECT COALESCE(SUM(total_cents), 0) FROM bookings WHERE status = 'confirmed'`).Scan(&confirmedTotal))
	require.NoError(t, testPool.QueryRow(t.Context(), `SELECT COALESCE(SUM(amount_cents), 0) FROM payments WHERE status = 'succeeded'`).Scan(&paymentsTotal))
	require.NoError(t, testPool.QueryRow(t.Context(), `SELECT COALESCE(SUM(amount_cents), 0) FROM financial_transactions WHERE type = 'sale'`).Scan(&saleRows))
	require.NoError(t, testPool.QueryRow(t.Context(), `SELECT COALESCE(-SUM(amount_cents), 0) FROM financial_transactions WHERE type = 'platform_fee'`).Scan(&feeRows))

	assert.Equal(t, int64(11250), confirmedTotal)
	assert.Equal(t, confirmedTotal, paymentsTotal)
	assert.Equal(t, confirmedTotal, saleRows)
	assert.Equal(t, domain.PlatformFee(11250, 500), feeRows)
	b := balanceOf(t, app, s.organizer.Token)
	assert.Equal(t, ledgerSum(t, s.organizer.ID.String()), b.Net-b.PaidOut)
	assert.Equal(t, 3, ledgerRows(t, "type = 'sale'"))
	assert.Equal(t, 3, ledgerRows(t, "type = 'platform_fee'"))
	assert.Equal(t, 1, ledgerRows(t, "type = 'payout'"))
}

func TestPayoutRequestIsValidatedAgainstAvailableBalance(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 10000, 10)
	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, s, 2)
	accountID := newPayoutAccount(t, app, s.organizer.Token)

	assert.Equal(t, http.StatusConflict, requestPayout(t, app, s.organizer.Token, accountID, 19001).Status)
	assert.Equal(t, http.StatusBadRequest, requestPayout(t, app, s.organizer.Token, accountID, 0).Status)
	assert.Equal(t, http.StatusBadRequest, requestPayout(t, app, s.organizer.Token, accountID, -5).Status)
	assert.Equal(t, http.StatusBadRequest, requestPayout(t, app, s.organizer.Token, "not-an-id", 100).Status)
	assert.Equal(t, http.StatusNotFound, requestPayout(t, app, s.organizer.Token, "2f9b3a51-0000-4000-8000-000000000000", 100).Status)

	mustRequestPayout(t, app, s.organizer.Token, accountID, 19000)
	b := balanceOf(t, app, s.organizer.Token)
	assert.Equal(t, int64(19000), b.Pending)
	assert.Equal(t, int64(0), b.Avail)
	assert.Equal(t, http.StatusConflict, requestPayout(t, app, s.organizer.Token, accountID, 1).Status)
}

func TestOrganizerCannotUseAnotherOrganizersPayoutAccount(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 10000, 10)
	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, s, 1)
	rival := app.Account(t, domain.RoleOrganizer)
	rivalAccount := newPayoutAccount(t, app, rival.Token)

	assert.Equal(t, http.StatusNotFound, requestPayout(t, app, s.organizer.Token, rivalAccount, 100).Status)
}

func TestApprovedPayoutReducesBalanceOnce(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	admin := app.Account(t, domain.RoleAdmin)
	s := newSale(t, app, 10000, 10)
	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, s, 2)
	accountID := newPayoutAccount(t, app, s.organizer.Token)
	p := mustRequestPayout(t, app, s.organizer.Token, accountID, 7000)

	res := review(t, app, admin.Token, p.ID, "approve")

	require.Equal(t, http.StatusOK, res.Status)
	var approved payoutBody
	res.Decode(&approved)
	assert.Equal(t, "approved", approved.Status)
	assert.Equal(t, "checked", approved.Notes)
	b := balanceOf(t, app, s.organizer.Token)
	assert.Equal(t, balanceBody{Gross: 20000, Online: 20000, Fee: 1000, Net: 19000, PaidOut: 7000, Avail: 12000}, b)
	assert.Equal(t, http.StatusConflict, review(t, app, admin.Token, p.ID, "approve").Status)
	assert.Equal(t, http.StatusConflict, review(t, app, admin.Token, p.ID, "reject").Status)
	assert.Equal(t, 1, ledgerRows(t, "type = 'payout'"))
	assert.Equal(t, int64(12000), balanceOf(t, app, s.organizer.Token).Avail)
}

func TestRejectedPayoutDoesNotChangeBalance(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	admin := app.Account(t, domain.RoleAdmin)
	s := newSale(t, app, 10000, 10)
	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, s, 2)
	accountID := newPayoutAccount(t, app, s.organizer.Token)
	p := mustRequestPayout(t, app, s.organizer.Token, accountID, 7000)

	res := review(t, app, admin.Token, p.ID, "reject")

	require.Equal(t, http.StatusOK, res.Status)
	b := balanceOf(t, app, s.organizer.Token)
	assert.Equal(t, int64(19000), b.Avail)
	assert.Equal(t, int64(0), b.PaidOut)
	assert.Equal(t, int64(0), b.Pending)
	assert.Equal(t, 0, ledgerRows(t, "type = 'payout'"))
	assert.Equal(t, http.StatusConflict, review(t, app, admin.Token, p.ID, "approve").Status)
	mustRequestPayout(t, app, s.organizer.Token, accountID, 19000)
}

func TestConcurrentPayoutRequestsCannotExceedBalance(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 10000, 10)
	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, s, 1)
	accountID := newPayoutAccount(t, app, s.organizer.Token)

	var wg sync.WaitGroup
	var created atomic.Int32
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if requestPayout(t, app, s.organizer.Token, accountID, 3000).Status == http.StatusCreated {
				created.Add(1)
			}
		}()
	}
	wg.Wait()

	assert.EqualValues(t, 3, created.Load())
	assert.Equal(t, int64(9000), balanceOf(t, app, s.organizer.Token).Pending)
}

func TestConcurrentApprovalsPayOnce(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	admin := app.Account(t, domain.RoleAdmin)
	s := newSale(t, app, 10000, 10)
	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, s, 1)
	p := mustRequestPayout(t, app, s.organizer.Token, newPayoutAccount(t, app, s.organizer.Token), 5000)

	var wg sync.WaitGroup
	var approved atomic.Int32
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if review(t, app, admin.Token, p.ID, "approve").Status == http.StatusOK {
				approved.Add(1)
			}
		}()
	}
	wg.Wait()

	assert.EqualValues(t, 1, approved.Load())
	assert.Equal(t, 1, ledgerRows(t, "type = 'payout'"))
	assert.Equal(t, int64(5000), balanceOf(t, app, s.organizer.Token).PaidOut)
}

func TestFinancialEndpointsAreRestrictedByRoleAndOwnership(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 10000, 10)
	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, s, 1)
	accountID := newPayoutAccount(t, app, s.organizer.Token)
	p := mustRequestPayout(t, app, s.organizer.Token, accountID, 1000)
	rival := app.Account(t, domain.RoleOrganizer)
	pos := assignedPOS(t, app, s, "pos@example.com")
	scanner := assignedScanner(t, app, s, "scanner@example.com")

	for name, token := range map[string]string{"attendee": app.Account(t, domain.RoleAttendee).Token, "pos": pos, "scanner": scanner, "admin": app.Account(t, domain.RoleAdmin).Token} {
		assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodGet, "/api/organizer/balance/", token, nil).Status, name)
		assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodGet, "/api/organizer/payouts/", token, nil).Status, name)
		assert.Equal(t, http.StatusForbidden, requestPayout(t, app, token, accountID, 100).Status, name)
	}
	for name, token := range map[string]string{"organizer": s.organizer.Token, "pos": pos, "scanner": scanner, "attendee": app.Account(t, domain.RoleAttendee).Token} {
		assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodGet, "/api/admin/payouts/", token, nil).Status, name)
		assert.Equal(t, http.StatusForbidden, review(t, app, token, p.ID, "approve").Status, name)
		assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodGet, "/api/admin/balances/", token, nil).Status, name)
	}
	assert.Equal(t, balanceBody{}, balanceOf(t, app, rival.Token))
	assert.Equal(t, http.StatusUnauthorized, app.Request(t, http.MethodGet, "/api/organizer/balance/", "", nil).Status)

	list := app.Request(t, http.MethodGet, "/api/organizer/payouts/", rival.Token, nil)
	var page struct{ Total int }
	list.Decode(&page)
	assert.Equal(t, 0, page.Total)
}

func TestAdminSeesAllPayoutsAndOrganizerBalances(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	admin := app.Account(t, domain.RoleAdmin)
	s := newSale(t, app, 10000, 10)
	_, err := testPool.Exec(t.Context(), `INSERT INTO organizer_profiles (user_id, organization_name) VALUES ($1, 'Olive Events')`, s.organizer.ID)
	require.NoError(t, err)
	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, s, 2)
	mustRequestPayout(t, app, s.organizer.Token, newPayoutAccount(t, app, s.organizer.Token), 4000)

	payouts := app.Request(t, http.MethodGet, "/api/admin/payouts/?status=pending", admin.Token, nil)
	require.Equal(t, http.StatusOK, payouts.Status)
	var page struct {
		Total int
		Items []struct {
			OrganizationName string `json:"organization_name"`
			AccountLast4     string `json:"account_last4"`
		}
	}
	payouts.Decode(&page)
	require.Equal(t, 1, page.Total)
	assert.Equal(t, "Olive Events", page.Items[0].OrganizationName)
	assert.Equal(t, "6789", page.Items[0].AccountLast4)
	assert.Equal(t, http.StatusBadRequest, app.Request(t, http.MethodGet, "/api/admin/payouts/?status=bogus", admin.Token, nil).Status)

	balances := app.Request(t, http.MethodGet, "/api/admin/balances/", admin.Token, nil)
	require.Equal(t, http.StatusOK, balances.Status)
	var bal struct {
		Items []struct {
			OrganizationName string `json:"organization_name"`
			Gross            int64  `json:"gross_cents"`
			Pending          int64  `json:"pending_payout_cents"`
			Avail            int64  `json:"available_cents"`
		}
	}
	balances.Decode(&bal)
	require.Len(t, bal.Items, 1)
	assert.Equal(t, int64(20000), bal.Items[0].Gross)
	assert.Equal(t, int64(4000), bal.Items[0].Pending)
	assert.Equal(t, int64(15000), bal.Items[0].Avail)
}
