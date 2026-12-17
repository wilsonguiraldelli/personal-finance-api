package interfaces

import (
	"context"
	"time"

	"financeiro-api/internal/shared/domain/model"
)

// IOpenFinanceService é o contrato com o provedor de open finance (hoje, a Pluggy).
type IOpenFinanceService interface {
	GetItem(ctx context.Context, itemID string) (*model.Item, error)
	ListAccounts(ctx context.Context, itemID string) ([]model.Account, error)
	GetAccount(ctx context.Context, accountID string) (*model.Account, error)
	ListBills(ctx context.Context, accountID string) ([]model.CreditCardBill, error)
	ListTransactions(ctx context.Context, accountID string, from, to time.Time) ([]model.Transaction, error)
	ListCategories(ctx context.Context) ([]model.Category, error)
}
