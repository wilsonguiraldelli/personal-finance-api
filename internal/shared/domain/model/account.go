package model

import (
	"time"

	"financeiro-api/internal/shared/domain/enum"
)

// Account é uma conta bancária ou um cartão de crédito vindo do open finance.
type Account struct {
	ID          string
	ItemID      string
	Institution string // nome do banco (connector da Pluggy)
	// Logo e cor do banco, vindos do item. Preenchidos pelo Catalog.
	InstitutionImageURL string
	InstitutionColor    string
	Name                string
	BankCode            string // código COMPE do banco (contas BANK), de bankData.transferNumber
	Number              string // conta, ou os 4 últimos dígitos do cartão
	Type                enum.AccountType
	Subtype             enum.AccountSubtype
	Balance             float64 // conta: saldo disponível · cartão: fatura aberta ainda não paga
	CurrencyCode        string
	Credit              *CreditData // só em cartões
}

// CreditData traz os dados de limite e vencimento do cartão. Vários campos podem vir nulos.
type CreditData struct {
	Brand                string
	CreditLimit          *float64
	AvailableCreditLimit *float64
	MinimumPayment       *float64
	BalanceDueDate       *time.Time
	BalanceCloseDate     *time.Time
}

func (a Account) IsCreditCard() bool {
	return a.Type == enum.AccountTypeCredit
}

func (a Account) IsBank() bool {
	return a.Type == enum.AccountTypeBank
}

// FilterAccounts devolve as contas que passam no predicado.
func FilterAccounts(accounts []Account, keep func(Account) bool) []Account {
	out := make([]Account, 0, len(accounts))
	for _, a := range accounts {
		if keep(a) {
			out = append(out, a)
		}
	}
	return out
}
