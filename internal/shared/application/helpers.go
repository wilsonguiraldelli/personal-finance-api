package application

import (
	"sort"
	"time"

	"financeiro-api/internal/shared/domain/model"
)

// Round2 arredonda para centavos (meio para longe do zero).
func Round2(v float64) float64 {
	if v < 0 {
		return -Round2(-v)
	}
	return float64(int64(v*100+0.5)) / 100
}

// SortTxDesc ordena os lançamentos do mais recente para o mais antigo.
func SortTxDesc(txs []model.Transaction) {
	sort.SliceStable(txs, func(i, j int) bool { return txs[i].Date.After(txs[j].Date) })
}

// MinTime devolve a menor das duas datas.
func MinTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

// Enrich junta ao lançamento o nome e o grupo da categoria.
func Enrich(t model.Transaction, cats model.Categories, inflow, isMine bool) model.StatementTransaction {
	return model.StatementTransaction{
		Transaction:       t,
		CategoryName:      cats.Name(t.CategoryID),
		CategoryGroup:     cats.Root(t.CategoryID),
		CategoryGroupName: cats.Name(cats.Root(t.CategoryID)),
		Inflow:            inflow,
		IsMine:            isMine,
	}
}
