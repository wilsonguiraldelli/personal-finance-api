package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"financeiro-api/internal/modules/cards/domain/model"
	sharedmodel "financeiro-api/internal/shared/domain/model"
)

func tx(last4 string) sharedmodel.Transaction {
	return sharedmodel.Transaction{ID: "t-" + last4, CardLast4: last4}
}

func TestOwnCards(t *testing.T) {
	own := model.NewOwnCards([]string{" 1234 ", ""})

	mixed := []sharedmodel.Transaction{tx("1234"), tx("9999"), tx("")}
	assert.True(t, own.AppliesTo(mixed))
	assert.True(t, own.IsMine(tx("1234"), true))
	assert.False(t, own.IsMine(tx("9999"), true), "adicional")
	assert.True(t, own.IsMine(tx(""), true), "sem final conta como meu")

	others := []sharedmodel.Transaction{tx("9999"), tx("")}
	assert.False(t, own.AppliesTo(others), "nenhuma compra com final da lista")
	assert.True(t, own.IsMine(tx("9999"), false), "filtro não se aplica: tudo é meu")

	empty := model.NewOwnCards(nil)
	assert.True(t, empty.Empty())
	assert.False(t, empty.AppliesTo(mixed))
	assert.True(t, empty.IsMine(tx("9999"), empty.AppliesTo(mixed)))
}

func TestIsBillPayment(t *testing.T) {
	assert.True(t, model.IsBillPayment(sharedmodel.Transaction{CategoryID: "05100000", Description: "Pgto"}))
	assert.True(t, model.IsBillPayment(sharedmodel.Transaction{Description: "Pagamento recebido"}))
	assert.True(t, model.IsBillPayment(sharedmodel.Transaction{Description: "PAGAMENTO DE FATURA"}))
	assert.False(t, model.IsBillPayment(sharedmodel.Transaction{CategoryID: "08010000", Description: "Mercado"}))
	assert.False(t, model.IsBillPayment(sharedmodel.Transaction{CategoryID: "05000000", Description: "Transferência"}))
}
