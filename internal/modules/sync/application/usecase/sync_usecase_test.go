package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	cardsmodel "financeiro-api/internal/modules/cards/domain/model"
	"financeiro-api/internal/modules/sync/application/usecase"
	"financeiro-api/internal/modules/sync/domain/model"
	"financeiro-api/internal/shared/application"
	"financeiro-api/internal/shared/domain/enum"
	"financeiro-api/internal/shared/domain/interfaces"
	sharedmodel "financeiro-api/internal/shared/domain/model"
	"financeiro-api/internal/shared/testutil"
)

var day = testutil.Day

var clock = application.WithClock(func() time.Time { return day("2026-12-15") })

// world: um item MeuPluggy (C6) com conta corrente e cartão, e um item Nubank com conta.
type world struct {
	bank, nubank, card []sharedmodel.Transaction
	bills              []sharedmodel.CreditCardBill
	txErr              string // conta cuja busca de lançamentos falha
}

func (w *world) provider() *testutil.MockProvider {
	accounts := map[string][]sharedmodel.Account{
		"meu": {
			{ID: "c6-acc", ItemID: "meu", Type: enum.AccountTypeBank, BankCode: "336", Balance: 1000},
			{ID: "cc", ItemID: "meu", Type: enum.AccountTypeCredit, Balance: 250, Number: "1234"},
		},
		"nu": {{ID: "nu-acc", ItemID: "nu", Type: enum.AccountTypeBank, Balance: 50}},
	}
	return &testutil.MockProvider{
		GetItemFn: func(_ context.Context, id string) (*sharedmodel.Item, error) {
			if id == "meu" {
				return &sharedmodel.Item{ID: id, ConnectorID: 200, ConnectorName: "MeuPluggy", ImageURL: "https://x/meu.png", Status: "UPDATED"}, nil
			}
			return &sharedmodel.Item{ID: id, ConnectorName: "Nubank", PrimaryColor: "#820ad1", Status: "UPDATED"}, nil
		},
		ListAccountsFn: func(_ context.Context, id string) ([]sharedmodel.Account, error) {
			return append([]sharedmodel.Account(nil), accounts[id]...), nil
		},
		ListBillsFn: func(context.Context, string) ([]sharedmodel.CreditCardBill, error) {
			return append([]sharedmodel.CreditCardBill(nil), w.bills...), nil
		},
		ListTransactionsFn: func(_ context.Context, id string, from, to time.Time) ([]sharedmodel.Transaction, error) {
			if id == w.txErr {
				return nil, interfaces.ErrProvider
			}
			var src []sharedmodel.Transaction
			switch id {
			case "c6-acc":
				src = w.bank
			case "nu-acc":
				src = w.nubank
			case "cc":
				src = w.card
			}
			var out []sharedmodel.Transaction
			for _, t := range src {
				if !t.Date.Before(from) && !t.Date.After(to) {
					t.AccountID = id
					out = append(out, t)
				}
			}
			return out, nil
		},
		ListCategoriesFn: func(context.Context) ([]sharedmodel.Category, error) {
			return []sharedmodel.Category{
				{ID: "08000000", Name: "Alimentação"},
				{ID: "08010000", Name: "Supermercado", ParentID: "08000000"},
				{ID: "05000000", Name: "Transferências"},
				{ID: "03000000", Name: "Investimentos"},
			}, nil
		},
	}
}

func run(t *testing.T, w *world, from string, own ...string) *model.Result {
	t.Helper()
	res, err := sync(w, from, own...)
	require.NoError(t, err)
	return res
}

func sync(w *world, from string, own ...string) (*model.Result, error) {
	catalog := application.NewCatalog(w.provider(), []string{"meu", "nu"}, testutil.Discard, clock)
	uc := usecase.NewSyncUseCase(catalog, cardsmodel.NewOwnCards(own))
	return uc.Sync(context.Background(), day(from))
}

func txByID(t *testing.T, r *model.Result, id string) model.SyncTx {
	t.Helper()
	for _, tx := range r.Transactions {
		if tx.ID == id {
			return tx
		}
	}
	t.Fatalf("lançamento %s não encontrado", id)
	return model.SyncTx{}
}

func billByID(t *testing.T, r *model.Result, id string) model.SyncBill {
	t.Helper()
	for _, b := range r.Bills {
		if b.ID == id {
			return b
		}
	}
	t.Fatalf("fatura %s não encontrada", id)
	return model.SyncBill{}
}

func TestSync_ResolvesInstitutionAndCategories(t *testing.T) {
	w := &world{bank: []sharedmodel.Transaction{{ID: "m", Date: day("2026-12-01"), Amount: -10, CategoryID: "08010000"}}}

	r := run(t, w, "2026-11-01")

	assert.Equal(t, model.RulesVersion, r.RulesVersion)
	assert.Equal(t, day("2026-11-01"), r.From)
	require.Len(t, r.Connections, 2)
	assert.Equal(t, "C6 Bank", r.Connections[0].Name)
	require.Len(t, r.Accounts, 3)
	assert.Equal(t, "C6 Bank", r.Accounts[0].Institution)
	assert.Equal(t, model.KindBank, r.Accounts[0].Kind)
	assert.Equal(t, model.KindCard, r.Accounts[1].Kind)
	m := txByID(t, r, "m")
	assert.Equal(t, "Supermercado", m.CategoryName)
	assert.Equal(t, "Alimentação", m.CategoryGroupName)
	assert.Equal(t, model.KindBank, m.Kind)
}

func TestSync_AssignsBillIDs(t *testing.T) {
	w := &world{
		bills: []sharedmodel.CreditCardBill{{ID: "b1", DueDate: day("2026-12-10"), ClosingDate: testutil.Ptr(day("2026-12-03")), TotalAmount: 400}},
		card: []sharedmodel.Transaction{
			{ID: "na-b1", Date: day("2026-11-20"), Amount: 400, BillID: "b1"},
			{ID: "aberta", Date: day("2026-12-05"), Amount: 250},
		},
	}

	r := run(t, w, "2026-11-01")

	assert.Equal(t, "b1", txByID(t, r, "na-b1").BillID)
	assert.Equal(t, "cc:open", txByID(t, r, "aberta").BillID)
	assert.Equal(t, model.KindCard, txByID(t, r, "aberta").Kind)
	open := billByID(t, r, "cc:open")
	assert.Equal(t, "cc", open.CardID)
	assert.Equal(t, cardsmodel.BillOpen, open.Status)
}

func TestSync_MineAndAdditionals(t *testing.T) {
	w := &world{card: []sharedmodel.Transaction{
		{ID: "meu", Date: day("2026-12-05"), Amount: 300, CardLast4: "1234"},
		{ID: "adicional", Date: day("2026-12-06"), Amount: 80, CardLast4: "9999"},
		{ID: "estorno", Date: day("2026-12-07"), Amount: -50, CardLast4: "1234", Description: "Estorno"},
		{ID: "pagto", Date: day("2026-12-08"), Amount: -400, CategoryID: "05100000", Description: "Pagamento recebido"},
	}}

	r := run(t, w, "2026-11-01", "1234")

	add := txByID(t, r, "adicional")
	assert.Equal(t, model.Additional, add.NotSpending)
	assert.Equal(t, 0.0, add.SpendAmount)
	assert.False(t, add.IsMine)
	assert.Equal(t, 300.0, txByID(t, r, "meu").SpendAmount)
	assert.Equal(t, -50.0, txByID(t, r, "estorno").SpendAmount)
	assert.True(t, txByID(t, r, "estorno").Inflow)
	pg := txByID(t, r, "pagto")
	assert.Equal(t, model.BillPayment, pg.NotSpending)
	assert.Equal(t, 0.0, pg.SpendAmount)
	open := billByID(t, r, "cc:open")
	require.NotNil(t, open.Mine)
	assert.Equal(t, 250.0, *open.Mine)
	assert.True(t, r.Accounts[1].FilterApplies)
}

func TestSync_BillMineNilOutsideWindow(t *testing.T) {
	w := &world{bills: []sharedmodel.CreditCardBill{
		{ID: "b-nov", DueDate: day("2026-11-12"), ClosingDate: testutil.Ptr(day("2026-11-05")), TotalAmount: 100},
		{ID: "b-out", DueDate: day("2026-10-12"), ClosingDate: testutil.Ptr(day("2026-10-05")), TotalAmount: 100},
		{ID: "b-set", DueDate: day("2026-09-12"), ClosingDate: testutil.Ptr(day("2026-09-05")), TotalAmount: 100},
	}}

	r := run(t, w, "2026-11-01")

	assert.Nil(t, billByID(t, r, "b-out").Mine, "fecha em 05/10, abre em 05/09: fora da busca")
	assert.Nil(t, billByID(t, r, "b-set").Mine)
	require.NotNil(t, billByID(t, r, "cc:open").Mine)
}

func TestSync_AccountExclusions(t *testing.T) {
	w := &world{
		bank: []sharedmodel.Transaction{
			{ID: "pix-out", Date: day("2026-12-02"), Amount: -500, CategoryID: "05000000"},
			{ID: "mercado", Date: day("2026-12-03"), Amount: -120.40, CategoryID: "08010000"},
			{ID: "aplicacao", Date: day("2026-12-04"), Amount: -1000, CategoryID: "03000000"},
			{ID: "fatura", Date: day("2026-12-10"), Amount: -400, CategoryID: "05100000"},
		},
		nubank: []sharedmodel.Transaction{{ID: "pix-in", Date: day("2026-12-02"), Amount: 500, CategoryID: "05000000"}},
		card:   []sharedmodel.Transaction{{ID: "pagto", Date: day("2026-12-10"), Amount: -400, CategoryID: "05100000", Description: "Pagamento recebido"}},
	}

	r := run(t, w, "2026-11-01")

	out := txByID(t, r, "pix-out")
	assert.Equal(t, model.OwnTransfer, out.NotSpending)
	assert.Equal(t, 0.0, out.SpendAmount)
	in := txByID(t, r, "pix-in")
	assert.Equal(t, model.OwnTransfer, in.NotSpending)
	assert.True(t, in.Inflow)
	assert.Equal(t, 0.0, in.SpendAmount)
	merc := txByID(t, r, "mercado")
	assert.Equal(t, model.NotSpending(""), merc.NotSpending)
	assert.Equal(t, 120.40, merc.SpendAmount)
	assert.False(t, merc.Inflow)
	assert.Equal(t, model.Investment, txByID(t, r, "aplicacao").NotSpending)
	assert.Equal(t, model.BillPayment, txByID(t, r, "fatura").NotSpending)
	assert.Equal(t, 0.0, txByID(t, r, "fatura").SpendAmount)
}

func TestSync_OnlyFromOnwards(t *testing.T) {
	w := &world{
		bank:   []sharedmodel.Transaction{{ID: "out", Date: day("2026-11-01"), Amount: -200, CategoryID: "05000000"}},
		nubank: []sharedmodel.Transaction{{ID: "in-antes", Date: day("2026-10-30"), Amount: 200, CategoryID: "05000000"}},
	}

	r := run(t, w, "2026-11-01")

	assert.Equal(t, model.OwnTransfer, txByID(t, r, "out").NotSpending, "o par de 30/10 foi buscado")
	for _, tx := range r.Transactions {
		assert.NotEqual(t, "in-antes", tx.ID, "antes de from não volta")
	}
}

func TestSync_SortedNewestFirst(t *testing.T) {
	w := &world{bank: []sharedmodel.Transaction{
		{ID: "a", Date: day("2026-11-02"), Amount: -1},
		{ID: "b", Date: day("2026-12-02"), Amount: -1},
	}}

	r := run(t, w, "2026-11-01")

	require.Len(t, r.Transactions, 2)
	assert.Equal(t, "b", r.Transactions[0].ID)
}

func TestSync_ProviderErrorFails(t *testing.T) {
	_, err := sync(&world{txErr: "nu-acc"}, "2026-11-01")

	assert.ErrorIs(t, err, interfaces.ErrProvider)
}

func TestSync_RejectsFromOutOfRange(t *testing.T) {
	for _, from := range []string{"2026-05-08", "2026-12-16"} {
		_, err := sync(&world{}, from)
		assert.ErrorIs(t, err, interfaces.ErrInvalidFrom, from)
	}
	_, err := sync(&world{}, "2026-05-09")
	assert.NoError(t, err, "220 dias antes de 15/12")
	_, err = sync(&world{}, "2026-06-01")
	assert.NoError(t, err, "sync completa: dia 1 de 6 meses atrás")
}
