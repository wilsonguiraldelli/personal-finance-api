// Package model tem o resultado da sincronização: tudo o que o app grava no SQLite,
// já resolvido (banco real, faturas, "meus gastos" e o que entra nos gastos).
package model

import (
	"time"

	cardsmodel "financeiro-api/internal/modules/cards/domain/model"
	sharedmodel "financeiro-api/internal/shared/domain/model"
)

// RulesVersion muda sempre que uma regra altera o que o app grava. O app, ao ver
// uma versão diferente da guardada, apaga os dados e faz a sincronização completa.
const RulesVersion = 1

// TxKind diz se o lançamento é de conta bancária ou de cartão.
type TxKind string

const (
	KindBank TxKind = "bank"
	KindCard TxKind = "card"
)

// NotSpending diz por que um lançamento não entra nos gastos do titular. Vazio = entra.
type NotSpending string

const (
	OwnTransfer NotSpending = "own_transfer"
	Investment  NotSpending = "investment"
	BillPayment NotSpending = "bill_payment"
	Additional  NotSpending = "additional"
)

// Result é a resposta do GET /sync.
type Result struct {
	SyncedAt     time.Time
	From         time.Time
	RulesVersion int
	Connections  []Connection
	Accounts     []SyncAccount
	Bills        []SyncBill
	Transactions []SyncTx
}

// Connection é um item da Pluggy, já com o nome do banco real.
type Connection struct {
	ID        string
	Name      string
	ImageURL  string
	Status    string
	UpdatedAt *time.Time
}

// SyncAccount é uma conta ou um cartão. FilterApplies só vale para cartões.
type SyncAccount struct {
	sharedmodel.Account
	Kind          TxKind
	FilterApplies bool
}

// SyncBill é uma fatura. A aberta tem id "<cardId>:open". Mine é nil quando a janela
// buscada não cobre a fatura inteira: o app mantém o valor que já tinha.
type SyncBill struct {
	ID             string
	CardID         string
	RefMonth       string
	Status         cardsmodel.BillStatus
	DueDate        *time.Time
	ClosingDate    *time.Time
	Amount         float64
	Mine           *float64
	MinimumPayment *float64
}

// SyncTx é um lançamento resolvido. SpendAmount é quanto ele conta nos gastos do titular.
type SyncTx struct {
	sharedmodel.StatementTransaction
	Kind        TxKind
	BillID      string // cartão: id da fatura (inclusive "<cardId>:open"); vazio se fora de toda fatura
	NotSpending NotSpending
	SpendAmount float64
}

// OpenBillID monta o id da fatura aberta de um cartão.
func OpenBillID(cardID string) string {
	return cardID + ":" + cardsmodel.OpenBillID
}
