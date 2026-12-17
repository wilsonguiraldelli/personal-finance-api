package model

import (
	"strings"

	sharedmodel "financeiro-api/internal/shared/domain/model"
)

// OwnCards guarda os finais dos cartões do titular (OWN_CARD_NUMBERS).
// Num cartão em que alguma compra traz um desses finais, só contam as compras deles
// (e as sem final, por segurança). Nos outros cartões, tudo conta.
type OwnCards struct {
	last4s map[string]bool
}

func NewOwnCards(last4s []string) OwnCards {
	set := map[string]bool{}
	for _, n := range last4s {
		if n = strings.TrimSpace(n); n != "" {
			set[n] = true
		}
	}
	return OwnCards{last4s: set}
}

// Empty diz se nenhum final foi configurado.
func (o OwnCards) Empty() bool {
	return len(o.last4s) == 0
}

// AppliesTo diz se o filtro vale para um cartão com esses lançamentos.
func (o OwnCards) AppliesTo(txs []sharedmodel.Transaction) bool {
	for _, t := range txs {
		if o.last4s[t.CardLast4] {
			return true
		}
	}
	return false
}

// IsMine diz se o lançamento é do titular. applies vem de AppliesTo do cartão.
func (o OwnCards) IsMine(t sharedmodel.Transaction, applies bool) bool {
	if !applies || t.CardLast4 == "" {
		return true
	}
	return o.last4s[t.CardLast4]
}

// Categoria da Pluggy "Credit card payment" e suas filhas.
const billPaymentCategoryPrefix = "0510"

// IsBillPayment diz se o lançamento é o pagamento de uma fatura anterior.
// Pagamento não é compra e nunca abate de "meus gastos".
func IsBillPayment(t sharedmodel.Transaction) bool {
	return strings.HasPrefix(t.CategoryID, billPaymentCategoryPrefix) ||
		strings.Contains(strings.ToUpper(t.Description), "PAGAMENTO")
}

// Mine soma o que é do titular (estornos abatem). Pagamento de fatura não entra.
// applies vem de AppliesTo do cartão.
func (o OwnCards) Mine(txs []sharedmodel.Transaction, applies bool) float64 {
	var sum float64
	for _, t := range txs {
		if IsBillPayment(t) || !o.IsMine(t, applies) {
			continue
		}
		sum += t.Amount
	}
	return round2(sum)
}
