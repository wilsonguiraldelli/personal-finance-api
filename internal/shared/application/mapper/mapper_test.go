package mapper_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"financeiro-api/internal/shared/application/mapper"
	"financeiro-api/internal/shared/domain/model"
)

func TestToTransactionResponses_PurchaseDetails(t *testing.T) {
	bought := time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC)
	txs := []model.StatementTransaction{
		{Transaction: model.Transaction{ID: "t1", Date: time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC), Amount: 120.5, Status: "PENDING",
			InstallmentNumber: 2, TotalInstallments: 3, PurchaseTotal: 361.5, PurchaseDate: &bought, MerchantName: "Bom Preço", MerchantCNPJ: "12345678000199"}},
		{Transaction: model.Transaction{ID: "t2", Date: time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC), Amount: 30, Status: "POSTED"}},
	}

	out := mapper.ToTransactionResponses(txs)

	require.Len(t, out, 2)
	assert.Equal(t, "PENDING", out[0].Status)
	require.NotNil(t, out[0].PurchaseDate)
	assert.Equal(t, "2026-10-05", *out[0].PurchaseDate)
	require.NotNil(t, out[0].PurchaseTotal)
	assert.Equal(t, 361.5, *out[0].PurchaseTotal)
	require.NotNil(t, out[0].MerchantName)
	assert.Equal(t, "Bom Preço", *out[0].MerchantName)
	assert.Equal(t, "12345678000199", *out[0].MerchantCNPJ)
	assert.Equal(t, "POSTED", out[1].Status)
	assert.Nil(t, out[1].PurchaseDate)
	assert.Nil(t, out[1].PurchaseTotal)
	assert.Nil(t, out[1].MerchantName)
}

func TestToTransactions_Counterparty(t *testing.T) {
	bal := 900.0
	base := model.Transaction{
		ID: "t", Date: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Balance: &bal,
		PaymentMethod: "PIX", ReferenceNumber: "E1", DescriptionRaw: "PIX RECEBIDO ANA",
		Payer:    model.Party{Name: "Ana", DocType: "CPF", DocValue: "12345678901", Bank: "001"},
		Receiver: model.Party{Name: "Eu"},
	}
	in := mapper.ToTransactionResponses([]model.StatementTransaction{{Transaction: base, Inflow: true}})
	require.NotNil(t, in[0].Payment)
	assert.Equal(t, "PIX", *in[0].Payment.Method)
	require.NotNil(t, in[0].Payment.Counterparty)
	assert.Equal(t, "Ana", in[0].Payment.Counterparty.Name, "entrada: a outra parte é quem pagou")
	assert.Equal(t, "001", *in[0].Payment.Counterparty.Bank)
	assert.Equal(t, 900.0, *in[0].Balance)
	assert.Equal(t, "PIX RECEBIDO ANA", *in[0].DescriptionRaw)

	out := mapper.ToTransactionResponses([]model.StatementTransaction{{Transaction: base, Inflow: false}})
	assert.Equal(t, "Eu", out[0].Payment.Counterparty.Name, "saída: a outra parte é quem recebeu")

	none := mapper.ToTransactionResponses([]model.StatementTransaction{{Transaction: model.Transaction{ID: "x"}}})
	assert.Nil(t, none[0].Payment)
	assert.Nil(t, none[0].Balance)
}
