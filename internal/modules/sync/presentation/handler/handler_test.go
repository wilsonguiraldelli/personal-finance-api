package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	cardsmodel "financeiro-api/internal/modules/cards/domain/model"
	"financeiro-api/internal/modules/sync/application/usecase"
	"financeiro-api/internal/modules/sync/presentation/handler"
	"financeiro-api/internal/shared/application"
	"financeiro-api/internal/shared/domain/enum"
	sharedmodel "financeiro-api/internal/shared/domain/model"
	"financeiro-api/internal/shared/testutil"
)

var day = testutil.Day

func newApp() *fiber.App {
	p := &testutil.MockProvider{
		GetItemFn: func(_ context.Context, id string) (*sharedmodel.Item, error) {
			return &sharedmodel.Item{ID: id, ConnectorName: "Nubank", PrimaryColor: "#820ad1", Status: "UPDATED"}, nil
		},
		ListAccountsFn: func(context.Context, string) ([]sharedmodel.Account, error) {
			return []sharedmodel.Account{
				{ID: "acc", ItemID: "nu", Type: enum.AccountTypeBank, Name: "Conta", Balance: 10},
				{ID: "cc", ItemID: "nu", Type: enum.AccountTypeCredit, Name: "Cartão", Balance: 99.9,
					Credit: &sharedmodel.CreditData{Brand: "MASTERCARD", CreditLimit: testutil.Ptr(1000.0)}},
			}, nil
		},
		ListBillsFn: func(context.Context, string) ([]sharedmodel.CreditCardBill, error) { return nil, nil },
		ListTransactionsFn: func(_ context.Context, id string, _, _ time.Time) ([]sharedmodel.Transaction, error) {
			if id == "cc" {
				return []sharedmodel.Transaction{{ID: "t1", AccountID: "cc", Date: day("2026-12-05"), Amount: 99.9, Description: "Mercado", Status: "POSTED"}}, nil
			}
			return nil, nil
		},
		ListCategoriesFn: func(context.Context) ([]sharedmodel.Category, error) { return nil, nil },
	}
	clock := application.WithClock(func() time.Time { return day("2026-12-15") })
	catalog := application.NewCatalog(p, []string{"nu"}, testutil.Discard, clock)
	app := fiber.New()
	handler.NewSyncHandler(usecase.NewSyncUseCase(catalog, cardsmodel.NewOwnCards(nil)), testutil.Discard).SetUpRoutes(app.Group("/api/v1"))
	return app
}

func get(t *testing.T, path string) (int, map[string]any) {
	t.Helper()
	resp, err := newApp().Test(httptest.NewRequest(http.MethodGet, path, nil))
	require.NoError(t, err)
	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	return resp.StatusCode, body
}

func TestSync_OK(t *testing.T) {
	status, body := get(t, "/api/v1/sync?from=2026-11-01")

	require.Equal(t, http.StatusOK, status)
	data := body["data"].(map[string]any)
	assert.Equal(t, 1.0, data["rules_version"])
	assert.Equal(t, "2026-11-01", data["from"])
	assert.NotEmpty(t, data["synced_at"])

	conns := data["connections"].([]any)
	require.Len(t, conns, 1)
	assert.Equal(t, "Nubank", conns[0].(map[string]any)["name"])

	accounts := data["accounts"].([]any)
	require.Len(t, accounts, 2)
	bank := accounts[0].(map[string]any)
	assert.Equal(t, "Nubank", bank["institution_name"])
	assert.Equal(t, "bank", bank["kind"])
	assert.Equal(t, "nu", bank["connection_id"])
	assert.Nil(t, bank["filter_applies"])
	card := accounts[1].(map[string]any)
	assert.Equal(t, "card", card["kind"])
	assert.Equal(t, "MASTERCARD", card["brand"])
	assert.Equal(t, false, card["filter_applies"])

	bills := data["bills"].([]any)
	require.Len(t, bills, 1)
	open := bills[0].(map[string]any)
	assert.Equal(t, "cc:open", open["id"])
	assert.Equal(t, "OPEN", open["status"])
	assert.Equal(t, 99.9, open["mine"])

	txs := data["transactions"].([]any)
	require.Len(t, txs, 1)
	tx := txs[0].(map[string]any)
	assert.Equal(t, 99.9, tx["spend_amount"])
	assert.Nil(t, tx["not_spending"])
	assert.Equal(t, "cc:open", tx["bill_id"])
	assert.Equal(t, "cc", tx["account_id"])
	assert.Equal(t, "card", tx["kind"])
	assert.Equal(t, "2026-12-05", tx["date"])
}

func TestSync_InvalidFrom(t *testing.T) {
	for _, q := range []string{"", "?from=2026-01-01", "?from=11-2026", "?from=2026-12-20"} {
		status, _ := get(t, "/api/v1/sync"+q)
		assert.Equal(t, http.StatusBadRequest, status, q)
	}
}
