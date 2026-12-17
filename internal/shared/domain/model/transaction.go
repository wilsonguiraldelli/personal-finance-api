package model

import "time"

// Transaction é um lançamento de conta ou de cartão.
type Transaction struct {
	ID                string
	AccountID         string
	Date              time.Time
	Description       string
	Amount            float64
	CurrencyCode      string
	Category          string // em inglês; pode vir vazio
	CategoryID        string
	Type              string // DEBIT ou CREDIT
	Status            string // POSTED ou PENDING
	BillID            string // cartão: fatura à qual o lançamento pertence
	CardLast4         string // cartão: final do cartão físico/virtual que fez a compra (vazio se a Pluggy não mandar)
	InstallmentNumber int
	TotalInstallments int
	PurchaseDate      *time.Time // cartão: data da compra (numa parcela, a data da compra original)
	PurchaseTotal     float64    // cartão: valor total da compra parcelada (0 se a Pluggy não mandar)
	MerchantName      string     // estabelecimento, quando a Pluggy identifica
	MerchantCNPJ      string

	// Conta: detalhes da operação (paymentData da Pluggy). Vazios quando o banco não manda.
	DescriptionRaw  string   // descrição completa, como veio do banco
	Balance         *float64 // saldo da conta depois da operação
	OperationType   string   // PIX, TED, TARIFA...
	PaymentMethod   string   // PIX, TED, BOLETO...
	ReferenceNumber string
	Reason          string
	Payer           Party
	Receiver        Party
}

// Party é quem pagou ou quem recebeu numa operação de conta.
type Party struct {
	Name     string
	DocType  string // CPF ou CNPJ
	DocValue string
	Bank     string // código do banco (COMPE)
	Branch   string
	Account  string
}
