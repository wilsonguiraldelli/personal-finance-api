// Package application guarda o que os módulos usam em comum: os items configurados,
// a posse das contas, as categorias e o relógio.
package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"financeiro-api/internal/shared/domain/interfaces"
	"financeiro-api/internal/shared/domain/model"
)

// A lista de categorias da Pluggy quase não muda: recarregamos uma vez por dia.
const categoriesTTL = 24 * time.Hour

// Catalog conhece os items (conexões) configurados e busca contas e categorias na Pluggy.
type Catalog struct {
	provider interfaces.IOpenFinanceService
	itemIDs  []string
	logger   *slog.Logger
	now      func() time.Time

	catMu      sync.Mutex
	categories model.Categories
	catLoaded  time.Time
}

type Option func(*Catalog)

// WithClock injeta o relógio, para os testes fixarem "hoje".
func WithClock(now func() time.Time) Option {
	return func(c *Catalog) { c.now = now }
}

func NewCatalog(provider interfaces.IOpenFinanceService, itemIDs []string, logger *slog.Logger, opts ...Option) *Catalog {
	c := &Catalog{provider: provider, itemIDs: itemIDs, logger: logger, now: time.Now}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// items são os Item IDs da pessoa da requisição; fora de uma requisição do app, os padrões.
func (c *Catalog) items(ctx context.Context) []string {
	if creds, ok := model.CredentialsFrom(ctx); ok {
		return creds.ItemIDs
	}
	return c.itemIDs
}

// Provider devolve o serviço de open finance, para os módulos buscarem faturas e lançamentos.
func (c *Catalog) Provider() interfaces.IOpenFinanceService {
	return c.provider
}

// Logger devolve o logger do catálogo.
func (c *Catalog) Logger() *slog.Logger {
	return c.logger
}

// Today é a data de hoje à meia-noite UTC, no mesmo formato das datas da Pluggy.
func (c *Catalog) Today() time.Time {
	n := c.now()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

// itemAccounts guarda o resultado de um item, buscado numa goroutine.
type itemAccounts struct {
	item     model.Item
	accounts []model.Account
	err      error
}

// FetchAll busca item e contas de cada item em paralelo e preenche os dados do banco em cada conta.
func (c *Catalog) FetchAll(ctx context.Context) ([]model.Item, []model.Account, error) {
	itemIDs := c.items(ctx)
	results := make([]itemAccounts, len(itemIDs))
	var wg sync.WaitGroup
	for i, id := range itemIDs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			item, err := c.provider.GetItem(ctx, id)
			if errors.Is(err, interfaces.ErrNotFound) {
				results[i].err = fmt.Errorf("%w: %s", interfaces.ErrUnknownItem, id)
				return
			}
			if err != nil {
				results[i].err = fmt.Errorf("item %s: %w", id, err)
				return
			}
			accounts, err := c.provider.ListAccounts(ctx, id)
			if err != nil {
				results[i].err = fmt.Errorf("contas do item %s: %w", id, err)
				return
			}
			resolveInstitution(item, accounts)
			for j := range accounts {
				setInstitution(&accounts[j], item)
			}
			results[i] = itemAccounts{item: *item, accounts: accounts}
		}()
	}
	wg.Wait()

	var items []model.Item
	var accounts []model.Account
	for _, r := range results {
		if r.err != nil {
			return nil, nil, r.err
		}
		items = append(items, r.item)
		accounts = append(accounts, r.accounts...)
	}
	return items, accounts, nil
}

// OwnedAccount garante que a conta pertence a um dos items configurados e preenche os dados do banco.
// Se o item falhar, a conta volta sem os dados do banco em vez de derrubar a tela.
func (c *Catalog) OwnedAccount(ctx context.Context, accountID string) (*model.Account, error) {
	acc, err := c.provider.GetAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}
	owned := false
	for _, id := range c.items(ctx) {
		if acc.ItemID == id {
			owned = true
			break
		}
	}
	if !owned {
		return nil, interfaces.ErrNotFound
	}
	if item, err := c.provider.GetItem(ctx, acc.ItemID); err == nil {
		if item.IsAggregator() {
			if siblings, err := c.provider.ListAccounts(ctx, acc.ItemID); err == nil {
				resolveInstitution(item, siblings)
			}
		}
		setInstitution(acc, item)
	} else {
		c.logger.WarnContext(ctx, "item indisponível", slog.String("item_id", acc.ItemID), slog.String("error", err.Error()))
	}
	return acc, nil
}

// resolveInstitution troca, nos itens do MeuPluggy, o nome do conector pelo banco real.
// O logo do MeuPluggy não representa o banco: sem logo, o app usa o estilo do banco.
func resolveInstitution(item *model.Item, accounts []model.Account) {
	if !item.IsAggregator() {
		return
	}
	name, color, ok := model.RealInstitution(accounts)
	if !ok {
		return
	}
	item.ConnectorName = name
	item.PrimaryColor = color
	item.ImageURL = ""
}

func setInstitution(acc *model.Account, item *model.Item) {
	acc.Institution = item.ConnectorName
	acc.InstitutionImageURL = item.ImageURL
	acc.InstitutionColor = item.PrimaryColor
}

// Categories guarda a lista de categorias em memória. Se a Pluggy falhar,
// os lançamentos saem como "Sem categoria" em vez de derrubar a tela.
func (c *Catalog) Categories(ctx context.Context) model.Categories {
	c.catMu.Lock()
	defer c.catMu.Unlock()
	if c.categories != nil && c.now().Sub(c.catLoaded) < categoriesTTL {
		return c.categories
	}
	list, err := c.provider.ListCategories(ctx)
	if err != nil {
		c.logger.WarnContext(ctx, "categorias indisponíveis", slog.String("error", err.Error()))
		if c.categories != nil {
			return c.categories
		}
		return model.Categories{}
	}
	cats := make(model.Categories, len(list))
	for _, cat := range list {
		cats[cat.ID] = cat
	}
	c.categories, c.catLoaded = cats, c.now()
	return cats
}
