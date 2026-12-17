// Package dto tem as partes do JSON que os módulos repetem.
package dto

// InstitutionResponse é o banco da conta ou do cartão.
type InstitutionResponse struct {
	Name     string  `json:"name"`
	ImageURL *string `json:"image_url"` // logo da Pluggy; null se não houver
	Color    *string `json:"color"`     // "#820ad1"; null se não houver
}

// TransactionResponse é um lançamento de extrato ou fatura.
type TransactionResponse struct {
	ID                string   `json:"id"`
	Date              string   `json:"date"` // AAAA-MM-DD
	Description       string   `json:"description"`
	Amount            float64  `json:"amount"`              // sinal da Pluggy: conta (+ entrada, − saída) · cartão (+ compra, − pagamento/estorno)
	Category          string   `json:"category"`            // nome em português ("Sem categoria" se não houver)
	CategoryGroup     string   `json:"category_group"`      // id da categoria de primeiro nível
	CategoryGroupName string   `json:"category_group_name"` // nome em português da categoria de primeiro nível
	Inflow            bool     `json:"inflow"`
	Installment       *string  `json:"installment"` // "2/10"; null se não for parcelado
	CardLast4         *string  `json:"card_last4"`  // final do cartão que fez a compra; null se não houver
	IsMine            bool     `json:"is_mine"`
	Status            string   `json:"status"`         // POSTED (lançada) ou PENDING (pendente)
	PurchaseDate      *string  `json:"purchase_date"`  // AAAA-MM-DD da compra; null se a Pluggy não mandar
	PurchaseTotal     *float64 `json:"purchase_total"` // valor total da compra parcelada; null se não houver
	MerchantName      *string  `json:"merchant_name"`
	MerchantCNPJ      *string  `json:"merchant_cnpj"`
	// Conta: detalhes da operação. null quando o banco não manda.
	DescriptionRaw *string          `json:"description_raw"`
	Balance        *float64         `json:"balance"` // saldo depois da operação
	OperationType  *string          `json:"operation_type"`
	Payment        *PaymentResponse `json:"payment"`
	// Conta: por que a saída não entra nos gastos do mês (own_transfer | investment | bill_payment); null = entra.
	NotSpending *string `json:"not_spending"`
}

// PaymentResponse: forma de pagamento e a outra parte (quem pagou numa entrada, quem recebeu numa saída).
type PaymentResponse struct {
	Method       *string        `json:"method"`
	Reference    *string        `json:"reference"`
	Reason       *string        `json:"reason"`
	Counterparty *PartyResponse `json:"counterparty"`
}

type PartyResponse struct {
	Name         string  `json:"name"`
	DocumentType *string `json:"document_type"`
	Document     *string `json:"document"`
	Bank         *string `json:"bank"`
	Branch       *string `json:"branch"`
	Account      *string `json:"account"`
}
