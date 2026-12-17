package model

import (
	"math"
	"sort"
	"strings"
	"time"

	sharedmodel "financeiro-api/internal/shared/domain/model"
)

// Exclusion diz por que um lançamento de conta não entra nos gastos do mês.
type Exclusion string

const (
	OwnTransfer Exclusion = "own_transfer" // entre contas do titular
	Investment  Exclusion = "investment"   // aplicação ou resgate
	BillPayment Exclusion = "bill_payment" // fatura de um cartão conectado (as compras já contam no cartão)
)

// Categorias da Pluggy (prefixo do categoryId, com o nome em inglês como reserva).
const (
	investmentPrefix = "03"
	samePersonPrefix = "04"
	transfersPrefix  = "05"
	investmentName   = "Investments"
	samePersonName   = "Same person transfer"
	pairWindow       = 2 * 24 * time.Hour
	amountTolerance  = 0.005
)

// Movements são os lançamentos de todas as contas conectadas, por conta.
// Banks são contas bancárias; Cards são cartões (pagamento recebido vem com valor negativo).
type Movements struct {
	Banks map[string][]sharedmodel.Transaction
	Cards map[string][]sharedmodel.Transaction
}

// Classify marca os lançamentos das contas bancárias que não são gasto:
//   - categoria "Same person transfer" → OwnTransfer; "Investments" → Investment;
//   - saída de uma conta com entrada do mesmo valor em outra conta conectada, em até 2 dias,
//     os dois lados de transferência (ou sem categoria) → OwnTransfer, ou BillPayment se a
//     entrada é o pagamento num cartão conectado. Cada entrada forma no máximo um par.
func (m Movements) Classify() map[string]Exclusion {
	ex := map[string]Exclusion{}
	type side struct {
		tx   sharedmodel.Transaction
		card bool
	}
	var outs []sharedmodel.Transaction
	var ins []side

	for _, acc := range sortedKeys(m.Banks) {
		for _, t := range m.Banks[acc] {
			switch {
			case isCategory(t, samePersonPrefix, samePersonName):
				ex[t.ID] = OwnTransfer
			case isCategory(t, investmentPrefix, investmentName):
				ex[t.ID] = Investment
			case !transferLike(t):
			case t.Amount < 0:
				outs = append(outs, t)
			case t.Amount > 0:
				ins = append(ins, side{tx: t})
			}
		}
	}
	// Entradas "Same person transfer" também servem de par para uma saída sem essa categoria.
	for _, acc := range sortedKeys(m.Banks) {
		for _, t := range m.Banks[acc] {
			if t.Amount > 0 && ex[t.ID] == OwnTransfer {
				ins = append(ins, side{tx: t})
			}
		}
	}
	for _, acc := range sortedKeys(m.Cards) {
		for _, t := range m.Cards[acc] {
			if t.Amount < 0 && transferLike(t) {
				ins = append(ins, side{tx: t, card: true})
			}
		}
	}

	sort.SliceStable(outs, func(i, j int) bool { return outs[i].Date.Before(outs[j].Date) })
	used := make([]bool, len(ins))
	for _, out := range outs {
		best := -1
		var bestGap time.Duration
		for i, in := range ins {
			if used[i] || in.tx.AccountID == out.AccountID {
				continue
			}
			if math.Abs(math.Abs(in.tx.Amount)-math.Abs(out.Amount)) > amountTolerance {
				continue
			}
			gap := absDuration(in.tx.Date.Sub(out.Date))
			if gap > pairWindow {
				continue
			}
			if best < 0 || gap < bestGap {
				best, bestGap = i, gap
			}
		}
		if best < 0 {
			continue
		}
		used[best] = true
		if ins[best].card {
			ex[out.ID] = BillPayment
			continue
		}
		ex[out.ID] = OwnTransfer
		ex[ins[best].tx.ID] = OwnTransfer
	}
	return ex
}

// Spent soma as saídas do mês (AAAA-MM) que não foram excluídas.
func Spent(txs []sharedmodel.Transaction, ex map[string]Exclusion, month string) float64 {
	total := 0.0
	for _, t := range txs {
		if t.Amount >= 0 || t.Date.Format("2006-01") != month {
			continue
		}
		if _, skip := ex[t.ID]; skip {
			continue
		}
		total -= t.Amount
	}
	return math.Round(total*100) / 100
}

func isCategory(t sharedmodel.Transaction, prefix, name string) bool {
	if t.CategoryID != "" {
		return strings.HasPrefix(t.CategoryID, prefix)
	}
	return t.Category == name
}

// transferLike: transferências (inclui pagamento de fatura) ou sem categoria. Compra no débito nunca forma par.
func transferLike(t sharedmodel.Transaction) bool {
	if t.CategoryID == "" {
		return t.Category == "" || strings.HasPrefix(t.Category, "Transfer") || t.Category == "Credit card payment"
	}
	return strings.HasPrefix(t.CategoryID, transfersPrefix) || strings.HasPrefix(t.CategoryID, samePersonPrefix)
}

func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

func sortedKeys(m map[string][]sharedmodel.Transaction) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
