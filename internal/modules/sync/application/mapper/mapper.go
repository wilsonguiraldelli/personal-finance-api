// Package mapper converte o resultado da sincronização para o JSON.
package mapper

import (
	"strings"
	"time"

	"financeiro-api/internal/modules/sync/domain/model"
	"financeiro-api/internal/modules/sync/presentation/dto"
	sharedmapper "financeiro-api/internal/shared/application/mapper"
	sharedmodel "financeiro-api/internal/shared/domain/model"
)

func ToSyncResponse(r *model.Result) dto.SyncResponse {
	out := dto.SyncResponse{
		SyncedAt:     r.SyncedAt.UTC().Format(time.RFC3339),
		From:         r.From.Format(time.DateOnly),
		RulesVersion: r.RulesVersion,
		Connections:  make([]dto.ConnectionResponse, 0, len(r.Connections)),
		Accounts:     make([]dto.AccountResponse, 0, len(r.Accounts)),
		Bills:        make([]dto.BillResponse, 0, len(r.Bills)),
		Transactions: make([]dto.TransactionResponse, 0, len(r.Transactions)),
	}
	for _, c := range r.Connections {
		conn := dto.ConnectionResponse{
			ID: c.ID, Name: c.Name, ImageURL: sharedmapper.Optional(c.ImageURL), Status: sharedmapper.Optional(c.Status),
		}
		if c.UpdatedAt != nil {
			s := c.UpdatedAt.UTC().Format(time.RFC3339)
			conn.UpdatedAt = &s
		}
		out.Connections = append(out.Connections, conn)
	}
	for _, a := range r.Accounts {
		out.Accounts = append(out.Accounts, toAccount(a))
	}
	for _, b := range r.Bills {
		out.Bills = append(out.Bills, dto.BillResponse{
			ID: b.ID, CardID: b.CardID, RefMonth: b.RefMonth, Status: strings.ToUpper(string(b.Status)),
			DueDate: sharedmapper.FormatDate(b.DueDate), ClosingDate: sharedmapper.FormatDate(b.ClosingDate),
			Amount: b.Amount, Mine: b.Mine, MinimumPayment: b.MinimumPayment,
		})
	}
	stxs := make([]sharedmodel.StatementTransaction, len(r.Transactions))
	for i, t := range r.Transactions {
		stxs[i] = t.StatementTransaction
	}
	for i, base := range sharedmapper.ToTransactionResponses(stxs) {
		t := r.Transactions[i]
		base.NotSpending = nil // vai no campo do sync, que inclui "additional"
		out.Transactions = append(out.Transactions, dto.TransactionResponse{
			TransactionResponse: base,
			AccountID:           t.AccountID,
			Kind:                string(t.Kind),
			BillID:              sharedmapper.Optional(t.BillID),
			NotSpending:         sharedmapper.Optional(string(t.NotSpending)),
			SpendAmount:         t.SpendAmount,
		})
	}
	return out
}

func toAccount(a model.SyncAccount) dto.AccountResponse {
	out := dto.AccountResponse{
		ID:                  a.ID,
		ConnectionID:        a.ItemID,
		Kind:                string(a.Kind),
		Subtype:             sharedmapper.Optional(string(a.Subtype)),
		Name:                a.Name,
		Number:              sharedmapper.Optional(a.Number),
		Balance:             a.Balance,
		Currency:            sharedmapper.Optional(a.CurrencyCode),
		InstitutionName:     a.Institution,
		InstitutionImageURL: sharedmapper.Optional(a.InstitutionImageURL),
		InstitutionColor:    sharedmapper.Optional(a.InstitutionColor),
	}
	if a.Kind != model.KindCard {
		return out
	}
	applies := a.FilterApplies
	out.FilterApplies = &applies
	if c := a.Credit; c != nil {
		out.Brand = sharedmapper.Optional(c.Brand)
		out.CreditLimit = c.CreditLimit
		out.AvailableLimit = c.AvailableCreditLimit
	}
	return out
}
