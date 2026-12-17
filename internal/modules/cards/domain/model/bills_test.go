package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"financeiro-api/internal/modules/cards/domain/model"
	sharedmodel "financeiro-api/internal/shared/domain/model"
	"financeiro-api/internal/shared/testutil"
)

var (
	day   = testutil.Day
	today = day("2026-12-15")
)

func TestBuildCard_OpenAndClosedBills(t *testing.T) {
	due := day("2026-12-20")
	acc := sharedmodel.Account{ID: "cc", Balance: 300.255, Credit: &sharedmodel.CreditData{BalanceDueDate: &due}}
	bills := []sharedmodel.CreditCardBill{
		{ID: "b-old", DueDate: day("2026-11-20"), TotalAmount: 700},
		{ID: "b-new", DueDate: day("2026-12-20"), TotalAmount: 900},
	}

	card := model.BuildCard(acc, bills, today)

	require.Len(t, card.Bills, 3)
	open := card.Bills[0]
	assert.Equal(t, model.OpenBillID, open.ID)
	assert.Equal(t, model.BillOpen, open.Status)
	assert.Equal(t, "2026-12", open.RefMonth, "vencimento repetido: a aberta vence em 20/01")
	assert.Equal(t, 300.26, open.Amount)
	assert.Equal(t, "b-new", card.Bills[1].ID)
	assert.Equal(t, model.BillClosed, card.Bills[1].Status)
	assert.Equal(t, model.BillPast, card.Bills[2].Status)
}

func TestBillWindow_UsesPreviousClosing(t *testing.T) {
	card := model.BuildCard(sharedmodel.Account{ID: "cc"}, []sharedmodel.CreditCardBill{
		{ID: "b1", DueDate: day("2026-12-10"), ClosingDate: testutil.Ptr(day("2026-12-03"))},
		{ID: "b0", DueDate: day("2026-11-10")}, // sem fechamento: vencimento − 7 dias
	}, today)

	start, end := model.BillWindow(card, 0, today)
	assert.Equal(t, day("2026-12-03"), start)
	assert.Equal(t, today, end)

	start, end = model.BillWindow(card, 1, today)
	assert.Equal(t, day("2026-11-03"), start)
	assert.Equal(t, day("2026-12-03"), end)

	from, to := model.FetchRange(card, 1, today)
	assert.Equal(t, day("2026-10-29"), from)
	assert.Equal(t, day("2026-12-08"), to)
}

func TestFilterBillTransactions_ByBillID(t *testing.T) {
	card := model.BuildCard(sharedmodel.Account{ID: "cc"}, []sharedmodel.CreditCardBill{
		{ID: "b1", DueDate: day("2026-12-10"), ClosingDate: testutil.Ptr(day("2026-12-03"))},
	}, today)
	txs := []sharedmodel.Transaction{
		{ID: "fechada", Date: day("2026-11-20"), BillID: "b1"},
		{ID: "aberta-sem-id", Date: day("2026-12-05")},
		{ID: "aberta-id-novo", Date: day("2026-12-06"), BillID: "b2"},
	}

	assert.Equal(t, []string{"fechada"}, ids(model.BillTransactions(txs, card, 1, today)))
	assert.Equal(t, []string{"aberta-sem-id", "aberta-id-novo"}, ids(model.BillTransactions(txs, card, 0, today)))
}

func TestFilterBillTransactions_ByDateWithoutBillIDs(t *testing.T) {
	card := model.BuildCard(sharedmodel.Account{ID: "cc"}, []sharedmodel.CreditCardBill{
		{ID: "b1", DueDate: day("2026-12-10"), ClosingDate: testutil.Ptr(day("2026-12-03"))},
	}, today)
	txs := []sharedmodel.Transaction{
		{ID: "antes", Date: day("2026-11-20")},
		{ID: "depois", Date: day("2026-12-04")},
	}
	start, end := model.BillWindow(card, 0, today)

	assert.Equal(t, []string{"depois"}, ids(model.FilterBillTransactions(txs, card, card.Bills[0], start, end)))
}

func TestOwnCardsMine(t *testing.T) {
	own := model.NewOwnCards([]string{"1234"})
	txs := []sharedmodel.Transaction{
		{Amount: 300, CardLast4: "1234"},
		{Amount: 500, CardLast4: "9999"},
		{Amount: 200.004},
		{Amount: -150, CategoryID: "05100000", Description: "Pagamento recebido"},
		{Amount: -50, CardLast4: "1234", Description: "Estorno"},
	}

	assert.Equal(t, 450.0, own.Mine(txs, true), "300 + 200 − 50; adicional e pagamento fora")
	assert.Equal(t, 950.0, own.Mine(txs, false), "filtro não se aplica: tudo menos o pagamento")
}

func ids(txs []sharedmodel.Transaction) []string {
	out := make([]string, 0, len(txs))
	for _, t := range txs {
		out = append(out, t.ID)
	}
	return out
}
