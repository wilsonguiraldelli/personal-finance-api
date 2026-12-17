package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToTransaction_CardLast4(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{"mascarado", `{"creditCardMetadata":{"cardNumber":"************1234"}}`, "1234"},
		{"só os 4 dígitos", `{"creditCardMetadata":{"cardNumber":"5678"}}`, "5678"},
		{"com espaços", `{"creditCardMetadata":{"cardNumber":"1234 **** ***9 9876"}}`, "9876"},
		{"sem cardNumber", `{"creditCardMetadata":{"billId":"b1"}}`, ""},
		{"sem metadata", `{}`, ""},
		{"menos de 4 dígitos", `{"creditCardMetadata":{"cardNumber":"**12"}}`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var pt pluggyTransaction
			require.NoError(t, json.Unmarshal([]byte(tt.raw), &pt))
			assert.Equal(t, tt.want, toTransaction(pt).CardLast4)
		})
	}
}

func TestToTransaction_PaymentData(t *testing.T) {
	raw := `{"description":"PIX ENVIADO","descriptionRaw":"PIX ENVIADO FULANO 123","balance":1500.5,
		"operationType":"PIX","paymentData":{"paymentMethod":"PIX","referenceNumber":"E123","reason":"aluguel",
		"payer":{"name":"Eu","documentNumber":{"type":"CPF","value":"12345678901"}},
		"receiver":{"name":" Loja X ","documentNumber":{"type":"CNPJ","value":"12345678000199"},
			"branchNumber":"0001","accountNumber":"12345-6","routingNumber":"260"}}}`
	var pt pluggyTransaction
	require.NoError(t, json.Unmarshal([]byte(raw), &pt))
	tx := toTransaction(pt)

	assert.Equal(t, "PIX ENVIADO FULANO 123", tx.DescriptionRaw)
	require.NotNil(t, tx.Balance)
	assert.Equal(t, 1500.5, *tx.Balance)
	assert.Equal(t, "PIX", tx.OperationType)
	assert.Equal(t, "PIX", tx.PaymentMethod)
	assert.Equal(t, "E123", tx.ReferenceNumber)
	assert.Equal(t, "aluguel", tx.Reason)
	assert.Equal(t, "Eu", tx.Payer.Name)
	assert.Equal(t, "CPF", tx.Payer.DocType)
	assert.Equal(t, "Loja X", tx.Receiver.Name)
	assert.Equal(t, "12345678000199", tx.Receiver.DocValue)
	assert.Equal(t, "260", tx.Receiver.Bank)
	assert.Equal(t, "0001", tx.Receiver.Branch)
	assert.Equal(t, "12345-6", tx.Receiver.Account)

	var empty pluggyTransaction
	require.NoError(t, json.Unmarshal([]byte(`{}`), &empty))
	e := toTransaction(empty)
	assert.Nil(t, e.Balance)
	assert.Equal(t, "", e.Payer.Name)
}
