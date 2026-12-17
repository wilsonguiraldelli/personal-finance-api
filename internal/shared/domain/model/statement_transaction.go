package model

// StatementTransaction é um lançamento de extrato ou fatura já com o nome da categoria em português.
type StatementTransaction struct {
	Transaction
	CategoryName      string
	CategoryGroup     string // id da categoria de primeiro nível (para ícone e cor no app)
	CategoryGroupName string // nome em português da categoria de primeiro nível
	Inflow            bool   // entrou dinheiro (conta) ou pagamento/estorno (cartão)
	IsMine            bool   // compra de um cartão do titular (sempre true em conta e sem filtro)
	NotSpending       string // conta: por que não entra nos gastos (own_transfer, investment, bill_payment); vazio = gasto
}
