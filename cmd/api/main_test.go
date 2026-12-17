package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"financeiro-api/internal/di"
	cardsmodel "financeiro-api/internal/modules/cards/domain/model"
	syncusecase "financeiro-api/internal/modules/sync/application/usecase"
	"financeiro-api/internal/shared/application"
	"financeiro-api/internal/shared/domain/model"
	"financeiro-api/internal/shared/testutil"
)

func testContainer() *di.Container {
	p := &testutil.MockProvider{
		GetItemFn: func(_ context.Context, id string) (*model.Item, error) {
			return &model.Item{ID: id, ConnectorName: "Nubank"}, nil
		},
		ListAccountsFn: func(context.Context, string) ([]model.Account, error) { return nil, nil },
	}
	catalog := application.NewCatalog(p, []string{"nu"}, testutil.Discard)
	return &di.Container{
		Logger:      testutil.Discard,
		APIToken:    "segredo",
		SyncUseCase: syncusecase.NewSyncUseCase(catalog, cardsmodel.NewOwnCards(nil)),
	}
}

func get(t *testing.T, path, token string) int {
	t.Helper()
	return getWith(t, path, token, true)
}

func getWith(t *testing.T, path, token string, pluggy bool) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if pluggy {
		req.Header.Set("X-Pluggy-Client-Id", "id")
		req.Header.Set("X-Pluggy-Client-Secret", "secret")
		req.Header.Set("X-Pluggy-Item-Ids", "nu")
	}
	resp, err := NewApp(testContainer()).Test(req)
	require.NoError(t, err)
	return resp.StatusCode
}

func TestRoutes_Registered(t *testing.T) {
	assert.Equal(t, http.StatusOK, get(t, "/health", ""))

	from := time.Now().UTC().AddDate(0, -1, 0).Format(time.DateOnly)
	path := "/api/v1/sync?from=" + from
	assert.Equal(t, http.StatusUnauthorized, get(t, path, ""))
	assert.Equal(t, http.StatusOK, get(t, path, "segredo"))
	assert.Equal(t, http.StatusPreconditionRequired, getWith(t, path, "segredo", false), "sem credenciais da Pluggy")

	for _, old := range []string{"/api/v1/cards", "/api/v1/accounts", "/api/v1/cards/numbers", "/api/v1/accounts/spending", "/api/v1/refresh"} {
		assert.Equal(t, http.StatusNotFound, get(t, old, "segredo"), old)
	}
}
