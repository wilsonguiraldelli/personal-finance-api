// Package testutil reúne dublês usados nos testes dos módulos.
package testutil

import (
	"context"
	"io"
	"log/slog"
	"time"

	"financeiro-api/internal/shared/domain/interfaces"
	"financeiro-api/internal/shared/domain/model"
)

// MockProvider: um campo-função por método da interface. Campo nil devolve ErrProvider.
type MockProvider struct {
	GetItemFn          func(ctx context.Context, itemID string) (*model.Item, error)
	ListAccountsFn     func(ctx context.Context, itemID string) ([]model.Account, error)
	GetAccountFn       func(ctx context.Context, accountID string) (*model.Account, error)
	ListBillsFn        func(ctx context.Context, accountID string) ([]model.CreditCardBill, error)
	ListTransactionsFn func(ctx context.Context, accountID string, from, to time.Time) ([]model.Transaction, error)
	ListCategoriesFn   func(ctx context.Context) ([]model.Category, error)
}

var _ interfaces.IOpenFinanceService = (*MockProvider)(nil)

func (m *MockProvider) GetItem(ctx context.Context, id string) (*model.Item, error) {
	if m.GetItemFn == nil {
		return nil, interfaces.ErrProvider
	}
	return m.GetItemFn(ctx, id)
}

func (m *MockProvider) ListAccounts(ctx context.Context, id string) ([]model.Account, error) {
	if m.ListAccountsFn == nil {
		return nil, interfaces.ErrProvider
	}
	return m.ListAccountsFn(ctx, id)
}

func (m *MockProvider) GetAccount(ctx context.Context, id string) (*model.Account, error) {
	if m.GetAccountFn == nil {
		return nil, interfaces.ErrProvider
	}
	return m.GetAccountFn(ctx, id)
}

func (m *MockProvider) ListBills(ctx context.Context, id string) ([]model.CreditCardBill, error) {
	if m.ListBillsFn == nil {
		return nil, interfaces.ErrProvider
	}
	return m.ListBillsFn(ctx, id)
}

func (m *MockProvider) ListTransactions(ctx context.Context, id string, from, to time.Time) ([]model.Transaction, error) {
	if m.ListTransactionsFn == nil {
		return nil, interfaces.ErrProvider
	}
	return m.ListTransactionsFn(ctx, id, from, to)
}

func (m *MockProvider) ListCategories(ctx context.Context) ([]model.Category, error) {
	if m.ListCategoriesFn == nil {
		return nil, interfaces.ErrProvider
	}
	return m.ListCategoriesFn(ctx)
}

// Discard é um logger que joga tudo fora.
var Discard = slog.New(slog.NewTextHandler(io.Discard, nil))

// Day converte "AAAA-MM-DD" em data UTC.
func Day(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

// Ptr devolve o endereço de uma cópia de v.
func Ptr[T any](v T) *T { return &v }
