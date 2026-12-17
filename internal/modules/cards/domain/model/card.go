// Package model tem as faturas, os cartões e o filtro "meus cartões".
package model

import (
	"time"

	sharedmodel "financeiro-api/internal/shared/domain/model"
)

// BillStatus diz em que pé está uma fatura.
type BillStatus string

const (
	BillOpen   BillStatus = "open"   // fatura atual, ainda recebendo compras
	BillClosed BillStatus = "closed" // fechada, vencimento ainda por vir
	BillPast   BillStatus = "past"   // fechada e com vencimento já passado
)

// OpenBillID identifica a fatura aberta, que na Pluggy não tem id próprio.
const OpenBillID = "open"

// CardBill é uma fatura do cartão, aberta ou fechada, já com o mês de referência.
// O mês de referência é o mês anterior ao vencimento (fatura que vence em 08/01 é a de dezembro).
type CardBill struct {
	ID             string
	AccountID      string
	RefMonth       string // AAAA-MM
	Status         BillStatus
	DueDate        *time.Time
	ClosingDate    *time.Time
	Amount         float64 // total da fatura, como a Pluggy devolve
	Mine           float64 // só as compras dos meus cartões; igual a Amount quando o filtro não se aplica
	MinimumPayment *float64
}

// CreditCard junta o cartão com suas faturas, mais recente primeiro (a aberta vem antes).
type CreditCard struct {
	Account       sharedmodel.Account
	Bills         []CardBill
	FilterApplies bool // alguma compra do cartão traz um final de OWN_CARD_NUMBERS
}

// RefMonth é o mês de referência de uma fatura com vencimento em due.
func RefMonth(due time.Time) string {
	first := time.Date(due.Year(), due.Month(), 1, 0, 0, 0, 0, time.UTC)
	return first.AddDate(0, -1, 0).Format("2006-01")
}
