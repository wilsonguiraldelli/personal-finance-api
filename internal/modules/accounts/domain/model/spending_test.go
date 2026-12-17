package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"financeiro-api/internal/modules/accounts/domain/model"
	sharedmodel "financeiro-api/internal/shared/domain/model"
	"financeiro-api/internal/shared/testutil"
)

var day = testutil.Day

func tx(id, acc, date string, amount float64, cat, catName string) sharedmodel.Transaction {
	return sharedmodel.Transaction{ID: id, AccountID: acc, Date: day(date), Amount: amount, CategoryID: cat, Category: catName}
}

func TestClassify_CategoryRules(t *testing.T) {
	m := model.Movements{
		Banks: map[string][]sharedmodel.Transaction{
			"bra": {
				tx("pix-eu", "bra", "2026-11-19", -4600, "04000000", "Same person transfer"),
				tx("rdb", "bra", "2026-11-05", -300, "03000000", "Investments"),
				tx("mercado", "bra", "2026-11-05", -50, "08010000", "Groceries"),
				tx("pix-amigo", "bra", "2026-11-05", -70, "05070000", "Transfer - PIX"),
				tx("pela-categoria-ingles", "bra", "2026-11-06", -10, "", "Same person transfer"),
			},
		},
	}
	ex := m.Classify()
	assert.Equal(t, model.OwnTransfer, ex["pix-eu"])
	assert.Equal(t, model.Investment, ex["rdb"])
	assert.Equal(t, model.OwnTransfer, ex["pela-categoria-ingles"])
	assert.NotContains(t, ex, "mercado")
	assert.NotContains(t, ex, "pix-amigo")
}

func TestClassify_PairsBetweenAccounts(t *testing.T) {
	m := model.Movements{
		Banks: map[string][]sharedmodel.Transaction{
			"bra": {
				tx("sai-8500", "bra", "2026-12-04", -8500, "05070000", "Transfer - PIX"),
				tx("sai-300", "bra", "2026-12-04", -300, "05070000", "Transfer - PIX"),
				tx("compra-120", "bra", "2026-12-04", -120, "08010000", "Groceries"),
				tx("longe", "bra", "2026-12-01", -77, "05070000", "Transfer - PIX"),
			},
			"nu": {
				tx("entra-8500", "nu", "2026-12-05", 8500, "04000000", "Same person transfer"),
				tx("entra-120", "nu", "2026-12-04", 120, "05000000", "Transfers"),
				tx("entra-77", "nu", "2026-12-04", 77, "05000000", "Transfers"),
				tx("salario-300", "nu", "2026-12-04", 300, "01010000", "Salary"),
			},
			"c6": {
				tx("entra-300", "c6", "2026-12-03", 300, "", ""),
			},
		},
	}
	ex := m.Classify()
	assert.Equal(t, model.OwnTransfer, ex["sai-8500"])
	assert.Equal(t, model.OwnTransfer, ex["entra-8500"])
	assert.Equal(t, model.OwnTransfer, ex["sai-300"], "par com a entrada de transferência, não com o salário")
	assert.Equal(t, model.OwnTransfer, ex["entra-300"])
	assert.NotContains(t, ex, "salario-300")
	assert.NotContains(t, ex, "compra-120", "compra no débito não forma par")
	assert.NotContains(t, ex, "entra-120")
	assert.NotContains(t, ex, "longe", "mais de 2 dias de diferença")
}

func TestClassify_EachInflowPairsOnce(t *testing.T) {
	m := model.Movements{
		Banks: map[string][]sharedmodel.Transaction{
			"bra": {
				tx("a", "bra", "2026-11-05", -5000, "05070000", ""),
				tx("b", "bra", "2026-11-05", -5000, "05070000", ""),
			},
			"nu": {tx("in", "nu", "2026-11-05", 5000, "04000000", "")},
		},
	}
	ex := m.Classify()
	paired := 0
	for _, id := range []string{"a", "b"} {
		if ex[id] == model.OwnTransfer {
			paired++
		}
	}
	assert.Equal(t, 1, paired)
}

func TestClassify_BillPaymentPairsWithCard(t *testing.T) {
	m := model.Movements{
		Banks: map[string][]sharedmodel.Transaction{
			"nu": {
				tx("fatura", "nu", "2026-11-24", -4360, "05100000", "Credit card payment"),
				tx("tuna", "nu", "2026-11-19", -129.98, "05100000", "Credit card payment"),
			},
		},
		Cards: map[string][]sharedmodel.Transaction{
			// No cartão, pagamento recebido vem negativo.
			"c6-cc": {tx("pagamento", "c6-cc", "2026-11-24", -4360, "05000000", "Transfers")},
		},
	}
	ex := m.Classify()
	assert.Equal(t, model.BillPayment, ex["fatura"])
	assert.NotContains(t, ex, "tuna", "pagamento sem fatura conectada conta como gasto")
	assert.NotContains(t, ex, "pagamento", "o lado do cartão não aparece em extrato de conta")
}

func TestSpent(t *testing.T) {
	txs := []sharedmodel.Transaction{
		tx("a", "bra", "2026-11-30", -10, "", ""),
		tx("b", "bra", "2026-12-01", -20.5, "", ""),
		tx("c", "bra", "2026-12-02", -100, "", ""),
		tx("d", "bra", "2026-12-03", 999, "", ""),
		tx("e", "bra", "2026-12-31", -1.25, "", ""),
	}
	ex := map[string]model.Exclusion{"c": model.OwnTransfer}
	assert.InDelta(t, 21.75, model.Spent(txs, ex, "2026-12"), 0.001)
}
