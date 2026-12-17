// Package mapper converte o que os módulos têm em comum para o JSON.
package mapper

import (
	"fmt"
	"time"

	"financeiro-api/internal/shared/domain/model"
	"financeiro-api/internal/shared/presentation/dto"
)

const dateLayout = time.DateOnly

// FormatDate devolve a data como AAAA-MM-DD, ou nil.
func FormatDate(t *time.Time) *string {
	if t == nil || t.IsZero() {
		return nil
	}
	s := t.Format(dateLayout)
	return &s
}

// Optional devolve nil para texto vazio.
func Optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func ToInstitution(a *model.Account) dto.InstitutionResponse {
	return dto.InstitutionResponse{
		Name:     a.Institution,
		ImageURL: Optional(a.InstitutionImageURL),
		Color:    Optional(a.InstitutionColor),
	}
}

func ToTransactionResponses(txs []model.StatementTransaction) []dto.TransactionResponse {
	out := make([]dto.TransactionResponse, len(txs))
	for i, t := range txs {
		out[i] = dto.TransactionResponse{
			ID:                t.ID,
			Date:              t.Date.Format(dateLayout),
			Description:       t.Description,
			Amount:            t.Amount,
			Category:          t.CategoryName,
			CategoryGroup:     t.CategoryGroup,
			CategoryGroupName: t.CategoryGroupName,
			Inflow:            t.Inflow,
			Installment:       installment(t.Transaction),
			CardLast4:         Optional(t.CardLast4),
			IsMine:            t.IsMine,
			Status:            t.Status,
			PurchaseTotal:     optionalAmount(t.PurchaseTotal),
			MerchantName:      Optional(t.MerchantName),
			MerchantCNPJ:      Optional(t.MerchantCNPJ),
			DescriptionRaw:    optionalIfDiffers(t.DescriptionRaw, t.Description),
			Balance:           t.Balance,
			OperationType:     Optional(t.OperationType),
			Payment:           payment(t),
			NotSpending:       Optional(t.NotSpending),
		}
		if t.PurchaseDate != nil {
			d := t.PurchaseDate.Format(dateLayout)
			out[i].PurchaseDate = &d
		}
	}
	return out
}

func optionalIfDiffers(s, other string) *string {
	if s == other {
		return nil
	}
	return Optional(s)
}

// payment junta a forma de pagamento e a outra parte da operação. nil se o banco não mandou nada.
func payment(t model.StatementTransaction) *dto.PaymentResponse {
	other := t.Receiver
	if t.Inflow {
		other = t.Payer
	}
	p := &dto.PaymentResponse{
		Method:    Optional(t.PaymentMethod),
		Reference: Optional(t.ReferenceNumber),
		Reason:    Optional(t.Reason),
	}
	if other.Name != "" || other.DocValue != "" {
		p.Counterparty = &dto.PartyResponse{
			Name:         other.Name,
			DocumentType: Optional(other.DocType),
			Document:     Optional(other.DocValue),
			Bank:         Optional(other.Bank),
			Branch:       Optional(other.Branch),
			Account:      Optional(other.Account),
		}
	}
	if p.Method == nil && p.Reference == nil && p.Reason == nil && p.Counterparty == nil {
		return nil
	}
	return p
}

// installment formata a parcela como "2/10". À vista (ou 1/1) fica nil.
func installment(t model.Transaction) *string {
	if t.InstallmentNumber <= 0 || t.TotalInstallments <= 1 {
		return nil
	}
	s := fmt.Sprintf("%d/%d", t.InstallmentNumber, t.TotalInstallments)
	return &s
}

// optionalAmount devolve nil para valor zero (a Pluggy não mandou).
func optionalAmount(v float64) *float64 {
	if v == 0 {
		return nil
	}
	return &v
}
