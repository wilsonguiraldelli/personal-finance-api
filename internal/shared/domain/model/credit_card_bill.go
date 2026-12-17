package model

import "time"

// CreditCardBill é uma fatura fechada de cartão, como a Pluggy devolve.
type CreditCardBill struct {
	ID                   string
	AccountID            string
	DueDate              time.Time
	ClosingDate          *time.Time
	TotalAmount          float64
	MinimumPaymentAmount *float64
	CurrencyCode         string
}
