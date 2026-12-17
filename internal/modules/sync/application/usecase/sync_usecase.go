// Package usecase monta a sincronização: busca tudo na Pluggy uma vez e aplica as regras
// de cartões e contas, para o app só gravar e consultar.
package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"time"

	accountsmodel "financeiro-api/internal/modules/accounts/domain/model"
	cardsmodel "financeiro-api/internal/modules/cards/domain/model"
	"financeiro-api/internal/modules/sync/domain/interfaces"
	"financeiro-api/internal/modules/sync/domain/model"
	"financeiro-api/internal/shared/application"
	sharedinterfaces "financeiro-api/internal/shared/domain/interfaces"
	sharedmodel "financeiro-api/internal/shared/domain/model"
)

const (
	// Folga antes de from, para casar transferências feitas na virada do mês.
	pairMargin = 3
	// A sincronização completa pede o dia 1 de 6 meses atrás (até ~214 dias); mais que isso é recusado.
	maxDays = 220
)

// SyncUseCase junta as regras de cartões e contas num resultado só.
type SyncUseCase struct {
	catalog *application.Catalog
	own     cardsmodel.OwnCards
	logger  *slog.Logger
}

var _ interfaces.ISyncUseCase = (*SyncUseCase)(nil)

func NewSyncUseCase(catalog *application.Catalog, own cardsmodel.OwnCards) *SyncUseCase {
	return &SyncUseCase{catalog: catalog, own: own, logger: catalog.Logger()}
}

// fetched guarda o que veio da Pluggy para uma conta.
type fetched struct {
	txs   []sharedmodel.Transaction
	bills []sharedmodel.CreditCardBill
}

// Sync busca items, contas, faturas e lançamentos de (from − 3 dias) até hoje e devolve
// tudo resolvido, só com os lançamentos de from em diante. Se uma conta falhar, falha tudo.
func (uc *SyncUseCase) Sync(ctx context.Context, from time.Time) (*model.Result, error) {
	today := uc.catalog.Today()
	if from.After(today) || from.Before(today.AddDate(0, 0, -maxDays)) {
		return nil, fmt.Errorf("%w: de %s a %s", sharedinterfaces.ErrInvalidFrom,
			today.AddDate(0, 0, -maxDays).Format(time.DateOnly), today.Format(time.DateOnly))
	}
	items, accounts, err := uc.catalog.FetchAll(ctx)
	if err != nil {
		return nil, err
	}
	start := from.AddDate(0, 0, -pairMargin)
	data, err := uc.fetch(ctx, accounts, start, today)
	if err != nil {
		return nil, err
	}
	cats := uc.catalog.Categories(ctx)
	own := uc.ownCards(ctx)

	res := &model.Result{SyncedAt: time.Now().UTC(), From: from, RulesVersion: model.RulesVersion}
	for _, it := range items {
		res.Connections = append(res.Connections, model.Connection{
			ID: it.ID, Name: it.ConnectorName, ImageURL: it.ImageURL, Status: it.Status, UpdatedAt: it.LastUpdatedAt,
		})
	}

	mv := accountsmodel.Movements{Banks: map[string][]sharedmodel.Transaction{}, Cards: map[string][]sharedmodel.Transaction{}}
	for _, a := range accounts {
		switch {
		case a.IsBank():
			mv.Banks[a.ID] = data[a.ID].txs
		case a.IsCreditCard():
			mv.Cards[a.ID] = data[a.ID].txs
		}
	}
	ex := mv.Classify()

	var txs []model.SyncTx
	for _, a := range accounts {
		switch {
		case a.IsBank():
			res.Accounts = append(res.Accounts, model.SyncAccount{Account: a, Kind: model.KindBank})
			txs = append(txs, bankTxs(data[a.ID].txs, ex, cats)...)
		case a.IsCreditCard():
			acc, bills, cardTxs := uc.card(a, data[a.ID], own, cats, start, today)
			res.Accounts = append(res.Accounts, acc)
			res.Bills = append(res.Bills, bills...)
			txs = append(txs, cardTxs...)
		}
	}

	for _, t := range txs {
		if !t.Date.Before(from) {
			res.Transactions = append(res.Transactions, t)
		}
	}
	sort.SliceStable(res.Transactions, func(i, j int) bool {
		return res.Transactions[i].Date.After(res.Transactions[j].Date)
	})
	return res, nil
}

// card monta as faturas do cartão, marca a fatura de cada lançamento e o que é do titular.
func (uc *SyncUseCase) card(a sharedmodel.Account, d fetched, own cardsmodel.OwnCards, cats sharedmodel.Categories, start, today time.Time) (model.SyncAccount, []model.SyncBill, []model.SyncTx) {
	card := cardsmodel.BuildCard(a, d.bills, today)
	applies := own.AppliesTo(d.txs)

	billOf := map[string]string{}
	bills := make([]model.SyncBill, 0, len(card.Bills))
	for i, b := range card.Bills {
		id := b.ID
		if b.Status == cardsmodel.BillOpen {
			id = model.OpenBillID(a.ID)
		}
		inBill := cardsmodel.BillTransactions(d.txs, card, i, today)
		for _, t := range inBill {
			if _, ok := billOf[t.ID]; !ok {
				billOf[t.ID] = id
			}
		}
		var mine *float64
		if rangeFrom, _ := cardsmodel.FetchRange(card, i, today); !rangeFrom.Before(start) {
			v := own.Mine(inBill, applies)
			mine = &v
		}
		bills = append(bills, model.SyncBill{
			ID: id, CardID: a.ID, RefMonth: b.RefMonth, Status: b.Status,
			DueDate: b.DueDate, ClosingDate: b.ClosingDate, Amount: b.Amount,
			Mine: mine, MinimumPayment: b.MinimumPayment,
		})
	}

	txs := make([]model.SyncTx, 0, len(d.txs))
	for _, t := range d.txs {
		isMine := own.IsMine(t, applies)
		stx := model.SyncTx{
			// Em cartão, valor negativo é pagamento ou estorno.
			StatementTransaction: application.Enrich(t, cats, t.Amount < 0, isMine),
			Kind:                 model.KindCard,
			BillID:               billOf[t.ID],
		}
		switch {
		case cardsmodel.IsBillPayment(t):
			stx.NotSpending = model.BillPayment
		case !isMine:
			stx.NotSpending = model.Additional
		default:
			stx.SpendAmount = application.Round2(t.Amount)
		}
		txs = append(txs, stx)
	}
	return model.SyncAccount{Account: a, Kind: model.KindCard, FilterApplies: applies}, bills, txs
}

// bankTxs marca as exclusões das contas; saída que sobra entra nos gastos.
func bankTxs(list []sharedmodel.Transaction, ex map[string]accountsmodel.Exclusion, cats sharedmodel.Categories) []model.SyncTx {
	out := make([]model.SyncTx, 0, len(list))
	for _, t := range list {
		stx := model.SyncTx{
			StatementTransaction: application.Enrich(t, cats, t.Amount > 0, true),
			Kind:                 model.KindBank,
		}
		if e, ok := ex[t.ID]; ok {
			stx.NotSpending = model.NotSpending(e)
			stx.StatementTransaction.NotSpending = string(e)
		} else if t.Amount < 0 {
			stx.SpendAmount = application.Round2(-t.Amount)
		}
		out = append(out, stx)
	}
	return out
}

// fetch busca em paralelo os lançamentos de cada conta e cartão e as faturas de cada cartão.
// Sem faturas (erro ou conector sem suporte), o cartão segue só com a aberta.
func (uc *SyncUseCase) fetch(ctx context.Context, accounts []sharedmodel.Account, start, today time.Time) (map[string]fetched, error) {
	out := map[string]fetched{}
	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		firstErr error
	)
	p := uc.catalog.Provider()
	for _, a := range accounts {
		if !a.IsBank() && !a.IsCreditCard() {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			var f fetched
			txs, err := p.ListTransactions(ctx, a.ID, start, today)
			if err == nil && a.IsCreditCard() {
				bills, berr := p.ListBills(ctx, a.ID)
				if berr != nil {
					uc.logger.WarnContext(ctx, "faturas indisponíveis para o cartão",
						slog.String("account_id", a.ID), slog.String("error", berr.Error()))
				}
				f.bills = bills
			}
			f.txs = txs
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = fmt.Errorf("lançamentos da conta %s: %w", a.ID, err)
				}
				return
			}
			out[a.ID] = f
		}()
	}
	wg.Wait()
	return out, firstErr
}

// ownCards: os finais da pessoa da requisição; fora de uma requisição do app, os padrões.
func (uc *SyncUseCase) ownCards(ctx context.Context) cardsmodel.OwnCards {
	if creds, ok := sharedmodel.CredentialsFrom(ctx); ok {
		return cardsmodel.NewOwnCards(creds.OwnCards)
	}
	return uc.own
}
