package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ticketing/tests/testutil"
)

func TestDocsArePublic(t *testing.T) {
	app := testutil.NewApp(t, testPool)

	page := app.Request(t, http.MethodGet, "/api/docs/", "", nil)
	spec := app.Request(t, http.MethodGet, "/api/docs/openapi.yaml", "", nil)

	require.Equal(t, http.StatusOK, page.Status)
	require.Equal(t, http.StatusOK, spec.Status)
	assert.Contains(t, string(spec.Bytes()), "openapi: 3.0.3")
}
