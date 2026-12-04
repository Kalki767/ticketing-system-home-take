package tests

import (
	"encoding/csv"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ticketing/domain"
	"ticketing/tests/testutil"
)

func readCSV(t *testing.T, res *testutil.Result) [][]string {
	t.Helper()
	require.Equal(t, http.StatusOK, res.Status)
	assert.True(t, strings.HasPrefix(res.ContentType, "text/csv"), res.ContentType)
	rows, err := csv.NewReader(strings.NewReader(string(res.Bytes()))).ReadAll()
	require.NoError(t, err)
	return rows
}

func TestOrganizerExportsOwnLedgerAsCSV(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 10000, 10)
	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, s, 2)

	rows := readCSV(t, app.Request(t, http.MethodGet, "/api/organizer/transactions/export/", s.organizer.Token, nil))

	require.Len(t, rows, 3)
	assert.Equal(t, []string{"date", "type", "booking_reference", "amount"}, rows[0])
	amounts := map[string]string{}
	for _, r := range rows[1:] {
		amounts[r[1]] = r[3]
	}
	assert.Equal(t, map[string]string{"sale": "200.00", "platform_fee": "-10.00"}, amounts)
}

func TestExportOnlyIncludesTheCallersLedger(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 10000, 10)
	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, s, 1)
	other := app.Account(t, domain.RoleOrganizer)

	rows := readCSV(t, app.Request(t, http.MethodGet, "/api/organizer/transactions/export/", other.Token, nil))

	assert.Len(t, rows, 1)
}

func TestAdminExportsOrganizerBalancesAndEscapesFormulas(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 10000, 10)
	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, s, 1)
	_, err := testPool.Exec(t.Context(),
		`INSERT INTO organizer_profiles (user_id, organization_name) VALUES ($1, '=HYPERLINK("x")')`, s.organizer.ID)
	require.NoError(t, err)
	admin := app.Account(t, domain.RoleAdmin)

	rows := readCSV(t, app.Request(t, http.MethodGet, "/api/admin/balances/export/", admin.Token, nil))

	require.Len(t, rows, 2)
	assert.Equal(t, "organizer", rows[0][0])
	assert.Equal(t, `'=HYPERLINK("x")`, rows[1][0])
	assert.Equal(t, "100.00", rows[1][3])
	assert.Equal(t, "95.00", rows[1][8])
}

func TestExportsAreRestrictedByRole(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	attendee := app.Account(t, domain.RoleAttendee)
	organizer := app.Account(t, domain.RoleOrganizer)

	cases := []struct{ path, token string }{
		{"/api/organizer/transactions/export/", attendee.Token},
		{"/api/admin/balances/export/", organizer.Token},
		{"/api/admin/balances/export/", attendee.Token},
		{"/api/organizer/transactions/export/", ""},
	}
	for _, c := range cases {
		res := app.Request(t, http.MethodGet, c.path, c.token, nil)
		assert.Contains(t, []int{http.StatusForbidden, http.StatusUnauthorized}, res.Status, c.path)
	}
}
