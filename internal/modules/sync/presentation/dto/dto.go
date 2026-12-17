// Package dto tem o JSON do GET /sync.
package dto

import shareddto "financeiro-api/internal/shared/presentation/dto"

// SyncQuery: from é obrigatório, em AAAA-MM-DD.
type SyncQuery struct {
	From string `query:"from"`
}

type SyncResponse struct {
	SyncedAt     string                `json:"synced_at"` // RFC 3339
	From         string                `json:"from"`      // AAAA-MM-DD
	RulesVersion int                   `json:"rules_version"`
	Connections  []ConnectionResponse  `json:"connections"`
	Accounts     []AccountResponse     `json:"accounts"`
	Bills        []BillResponse        `json:"bills"`
	Transactions []TransactionResponse `json:"transactions"`
}

type ConnectionResponse struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	ImageURL  *string `json:"image_url"`
	Status    *string `json:"status"`
	UpdatedAt *string `json:"updated_at"` // RFC 3339
}

// AccountResponse é uma conta (kind "bank") ou um cartão (kind "card").
// brand, credit_limit, available_limit e filter_applies só vêm nos cartões.
type AccountResponse struct {
	ID                  string   `json:"id"`
	ConnectionID        string   `json:"connection_id"`
	Kind                string   `json:"kind"`
	Subtype             *string  `json:"subtype"`
	Name                string   `json:"name"`
	Number              *string  `json:"number"`
	Balance             float64  `json:"balance"`
	Currency            *string  `json:"currency"`
	InstitutionName     string   `json:"institution_name"`
	InstitutionImageURL *string  `json:"institution_image_url"`
	InstitutionColor    *string  `json:"institution_color"`
	Brand               *string  `json:"brand"`
	CreditLimit         *float64 `json:"credit_limit"`
	AvailableLimit      *float64 `json:"available_limit"`
	FilterApplies       *bool    `json:"filter_applies"`
}

// BillResponse: mine é null quando a sincronização não cobriu a fatura inteira.
type BillResponse struct {
	ID             string   `json:"id"`
	CardID         string   `json:"card_id"`
	RefMonth       string   `json:"ref_month"`
	Status         string   `json:"status"` // OPEN | CLOSED | PAST
	DueDate        *string  `json:"due_date"`
	ClosingDate    *string  `json:"closing_date"`
	Amount         float64  `json:"amount"`
	Mine           *float64 `json:"mine"`
	MinimumPayment *float64 `json:"minimum_payment"`
}

// TransactionResponse é o lançamento de extrato/fatura com o que o app grava no SQLite.
type TransactionResponse struct {
	shareddto.TransactionResponse
	AccountID string  `json:"account_id"`
	Kind      string  `json:"kind"`    // bank | card
	BillID    *string `json:"bill_id"` // cartão: fatura do lançamento ("<cardId>:open" na aberta)
	// own_transfer | investment | bill_payment | additional; null = entra nos gastos.
	NotSpending *string `json:"not_spending"`
	SpendAmount float64 `json:"spend_amount"` // quanto conta nos gastos do titular
}
