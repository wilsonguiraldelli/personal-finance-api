package model

import (
	"math"
	"sort"
	"time"

	sharedmodel "financeiro-api/internal/shared/domain/model"
)

const (
	// Sem data de fechamento, estimamos o fechamento 7 dias antes do vencimento.
	closingBeforeDue = 7 * 24 * time.Hour
	// Folga ao buscar lançamentos de uma fatura, para pegar compras lançadas com atraso.
	billFetchSlack = 5
)

// BuildCard monta as faturas do cartão: a aberta (saldo do cartão) e as fechadas da Pluggy,
// cada uma com mês de referência e status. Mais recente primeiro. Mine começa igual ao total.
func BuildCard(acc sharedmodel.Account, bills []sharedmodel.CreditCardBill, today time.Time) CreditCard {
	sortBillsDesc(bills)
	out := CreditCard{Account: acc}

	closed := make([]CardBill, 0, len(bills))
	for _, b := range bills {
		due := b.DueDate
		status := BillClosed
		if due.Before(today) {
			status = BillPast
		}
		amount := round2(b.TotalAmount)
		closed = append(closed, CardBill{
			ID:             b.ID,
			AccountID:      acc.ID,
			RefMonth:       RefMonth(due),
			Status:         status,
			DueDate:        &due,
			ClosingDate:    b.ClosingDate,
			Amount:         amount,
			Mine:           amount,
			MinimumPayment: b.MinimumPaymentAmount,
		})
	}

	amount := round2(acc.Balance)
	open := CardBill{ID: OpenBillID, AccountID: acc.ID, Status: BillOpen, Amount: amount, Mine: amount}
	if c := acc.Credit; c != nil {
		open.DueDate = c.BalanceDueDate
		open.ClosingDate = c.BalanceCloseDate
		open.MinimumPayment = c.MinimumPayment
	}
	// Alguns conectores repetem no cartão o vencimento da última fatura fechada:
	// nesse caso a aberta vence um mês depois dela.
	if len(closed) > 0 && (open.DueDate == nil || !open.DueDate.After(*closed[0].DueDate)) {
		next := closed[0].DueDate.AddDate(0, 1, 0)
		open.DueDate = &next
		open.ClosingDate = nil
	}
	if open.DueDate != nil {
		open.RefMonth = RefMonth(*open.DueDate)
	} else {
		open.RefMonth = today.Format("2006-01")
	}

	out.Bills = append([]CardBill{open}, closed...)
	return out
}

// BillWindow devolve o período de compras de uma fatura: (início, fim].
// O fim é o fechamento (ou vencimento − 7 dias); o início é o fechamento da fatura anterior.
func BillWindow(card CreditCard, idx int, today time.Time) (time.Time, time.Time) {
	b := card.Bills[idx]
	end := today
	if b.Status != BillOpen {
		end = closingOf(b)
	}
	start := end.AddDate(0, 0, -31)
	if idx+1 < len(card.Bills) {
		start = closingOf(card.Bills[idx+1])
	}
	return start, end
}

// FetchRange é o período pedido à Pluggy para os lançamentos de uma fatura (com folga).
func FetchRange(card CreditCard, idx int, today time.Time) (time.Time, time.Time) {
	start, end := BillWindow(card, idx, today)
	return start.AddDate(0, 0, -billFetchSlack), minTime(end.AddDate(0, 0, billFetchSlack), today)
}

func closingOf(b CardBill) time.Time {
	if b.ClosingDate != nil {
		return *b.ClosingDate
	}
	if b.DueDate != nil {
		return b.DueDate.Add(-closingBeforeDue)
	}
	return time.Time{}
}

// BillTransactions separa, de um histórico maior, os lançamentos da fatura idx,
// com o mesmo recorte que CardStatement pede à Pluggy.
func BillTransactions(txs []sharedmodel.Transaction, card CreditCard, idx int, today time.Time) []sharedmodel.Transaction {
	from, to := FetchRange(card, idx, today)
	limit := to.AddDate(0, 0, 1) // a Pluggy inclui o dia final inteiro
	inRange := make([]sharedmodel.Transaction, 0, len(txs))
	for _, t := range txs {
		if !t.Date.Before(from) && t.Date.Before(limit) {
			inRange = append(inRange, t)
		}
	}
	start, end := BillWindow(card, idx, today)
	return FilterBillTransactions(inRange, card, card.Bills[idx], start, end)
}

// FilterBillTransactions fica só com os lançamentos da fatura. Conectores de open finance
// mandam o billId em cada lançamento; nos outros, vale a data dentro do período da fatura.
func FilterBillTransactions(txs []sharedmodel.Transaction, card CreditCard, bill CardBill, start, end time.Time) []sharedmodel.Transaction {
	hasBillIDs := false
	closedIDs := map[string]bool{}
	for _, b := range card.Bills {
		if b.Status != BillOpen {
			closedIDs[b.ID] = true
		}
	}
	for _, t := range txs {
		if t.BillID != "" {
			hasBillIDs = true
			break
		}
	}
	out := make([]sharedmodel.Transaction, 0, len(txs))
	for _, t := range txs {
		inWindow := t.Date.After(start) && !t.Date.After(end)
		var keep bool
		switch {
		case !hasBillIDs:
			keep = inWindow
		case bill.Status == BillOpen:
			keep = (t.BillID == "" && t.Date.After(start)) || (t.BillID != "" && !closedIDs[t.BillID])
		default:
			keep = t.BillID == bill.ID
		}
		if keep {
			out = append(out, t)
		}
	}
	return out
}

func sortBillsDesc(bills []sharedmodel.CreditCardBill) {
	sort.SliceStable(bills, func(i, j int) bool { return bills[i].DueDate.After(bills[j].DueDate) })
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
