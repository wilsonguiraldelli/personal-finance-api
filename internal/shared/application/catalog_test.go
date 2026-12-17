package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"financeiro-api/internal/shared/application"
	"financeiro-api/internal/shared/domain/enum"
	"financeiro-api/internal/shared/domain/interfaces"
	"financeiro-api/internal/shared/domain/model"
	"financeiro-api/internal/shared/testutil"
)

func provider() *testutil.MockProvider {
	accounts := map[string][]model.Account{
		"nu":   {{ID: "nu-acc", ItemID: "nu", Type: enum.AccountTypeBank}, {ID: "nu-cc", ItemID: "nu", Type: enum.AccountTypeCredit}},
		"itau": {{ID: "itau-acc", ItemID: "itau", Type: enum.AccountTypeBank}},
	}
	return &testutil.MockProvider{
		GetItemFn: func(_ context.Context, id string) (*model.Item, error) {
			if id == "nu" {
				return &model.Item{ID: id, ConnectorName: "Nubank", ImageURL: "https://img/nu.svg", PrimaryColor: "#820ad1"}, nil
			}
			return &model.Item{ID: id, ConnectorName: "Itaú"}, nil
		},
		ListAccountsFn: func(_ context.Context, id string) ([]model.Account, error) {
			return append([]model.Account(nil), accounts[id]...), nil
		},
		GetAccountFn: func(_ context.Context, id string) (*model.Account, error) {
			for _, list := range accounts {
				for _, a := range list {
					if a.ID == id {
						return &a, nil
					}
				}
			}
			return &model.Account{ID: id, ItemID: "outro-usuario"}, nil
		},
	}
}

func TestCatalog_FetchAllFillsInstitution(t *testing.T) {
	c := application.NewCatalog(provider(), []string{"nu", "itau"}, testutil.Discard)

	items, accounts, err := c.FetchAll(context.Background())

	require.NoError(t, err)
	require.Len(t, items, 2)
	assert.Equal(t, "Nubank", items[0].ConnectorName)
	require.Len(t, accounts, 3)
	assert.Equal(t, "Nubank", accounts[1].Institution)
	assert.Equal(t, "https://img/nu.svg", accounts[1].InstitutionImageURL)
	assert.Equal(t, "#820ad1", accounts[1].InstitutionColor)
	assert.Equal(t, "Itaú", accounts[2].Institution)
}

func TestCatalog_FetchAllItemErrorFails(t *testing.T) {
	p := provider()
	p.GetItemFn = func(context.Context, string) (*model.Item, error) { return nil, interfaces.ErrProvider }
	c := application.NewCatalog(p, []string{"nu"}, testutil.Discard)

	_, _, err := c.FetchAll(context.Background())

	assert.True(t, errors.Is(err, interfaces.ErrProvider))
}

func TestCatalog_OwnedAccount(t *testing.T) {
	c := application.NewCatalog(provider(), []string{"nu"}, testutil.Discard)

	acc, err := c.OwnedAccount(context.Background(), "nu-cc")
	require.NoError(t, err)
	assert.Equal(t, "Nubank", acc.Institution)
	assert.Equal(t, "https://img/nu.svg", acc.InstitutionImageURL)
	assert.Equal(t, "#820ad1", acc.InstitutionColor)

	_, err = c.OwnedAccount(context.Background(), "itau-acc")
	assert.True(t, errors.Is(err, interfaces.ErrNotFound), "item não configurado")
	_, err = c.OwnedAccount(context.Background(), "de-outro")
	assert.True(t, errors.Is(err, interfaces.ErrNotFound))
}

func TestCatalog_CategoriesCachedAndFallback(t *testing.T) {
	p := provider()
	calls := 0
	p.ListCategoriesFn = func(context.Context) ([]model.Category, error) {
		calls++
		if calls == 1 {
			return nil, interfaces.ErrProvider
		}
		return []model.Category{{ID: "08000000", Name: "Alimentação"}}, nil
	}
	now := testutil.Day("2026-12-15")
	c := application.NewCatalog(p, []string{"nu"}, testutil.Discard, application.WithClock(func() time.Time { return now }))

	assert.Empty(t, c.Categories(context.Background()), "Pluggy fora: categorias vazias")
	assert.Equal(t, "Alimentação", c.Categories(context.Background()).Name("08000000"))
	assert.Equal(t, "Alimentação", c.Categories(context.Background()).Name("08000000"))
	assert.Equal(t, 2, calls, "guardadas depois de carregar")
}

func TestCatalog_TodayAndProvider(t *testing.T) {
	p := provider()
	c := application.NewCatalog(p, nil, testutil.Discard,
		application.WithClock(func() time.Time { return time.Date(2026, 12, 15, 22, 30, 0, 0, time.UTC) }))

	assert.Equal(t, testutil.Day("2026-12-15"), c.Today())
	assert.Same(t, p, c.Provider())
}

func TestRound2(t *testing.T) {
	assert.Equal(t, 10.13, application.Round2(10.125))
	assert.Equal(t, -10.13, application.Round2(-10.125))
	assert.Equal(t, 0.3, application.Round2(0.1+0.2))
}

// Itens conectados pelo MeuPluggy vêm todos com o conector "MeuPluggy": o banco real sai do
// código COMPE da conta corrente (bankData.transferNumber) ou, sem código conhecido, do nome dela.
func meuPluggyProvider() *testutil.MockProvider {
	accounts := map[string][]model.Account{
		"i-brad": {{ID: "brad-cc", ItemID: "i-brad", Type: enum.AccountTypeCredit}, {ID: "brad-acc", ItemID: "i-brad", Type: enum.AccountTypeBank, Name: "Banco Bradesco", BankCode: "237"}},
		"i-nu":   {{ID: "nu-acc", ItemID: "i-nu", Type: enum.AccountTypeBank, Name: "Nu Pagamentos S.A. - Instituição de Pagamento", BankCode: "260"}, {ID: "nu-cc", ItemID: "i-nu", Type: enum.AccountTypeCredit}},
		"i-x":    {{ID: "x-acc", ItemID: "i-x", Type: enum.AccountTypeBank, Name: "Banco Exemplo S.A. - Conta", BankCode: "999"}, {ID: "x-cc", ItemID: "i-x", Type: enum.AccountTypeCredit}},
		"i-card": {{ID: "only-cc", ItemID: "i-card", Type: enum.AccountTypeCredit}},
	}
	return &testutil.MockProvider{
		GetItemFn: func(_ context.Context, id string) (*model.Item, error) {
			return &model.Item{ID: id, ConnectorID: 200, ConnectorName: "MeuPluggy", ImageURL: "https://cdn/200.svg"}, nil
		},
		ListAccountsFn: func(_ context.Context, id string) ([]model.Account, error) {
			return append([]model.Account(nil), accounts[id]...), nil
		},
		GetAccountFn: func(_ context.Context, id string) (*model.Account, error) {
			for _, list := range accounts {
				for _, a := range list {
					if a.ID == id {
						return &a, nil
					}
				}
			}
			return nil, interfaces.ErrNotFound
		},
	}
}

func TestCatalog_MeuPluggyResolvesRealBank(t *testing.T) {
	c := application.NewCatalog(meuPluggyProvider(), []string{"i-brad", "i-nu", "i-x", "i-card"}, testutil.Discard)

	items, accounts, err := c.FetchAll(context.Background())

	require.NoError(t, err)
	byID := map[string]model.Account{}
	for _, a := range accounts {
		byID[a.ID] = a
	}
	assert.Equal(t, "Bradesco", byID["brad-cc"].Institution)
	assert.Equal(t, "#cc092f", byID["brad-cc"].InstitutionColor)
	assert.Empty(t, byID["brad-cc"].InstitutionImageURL, "o logo do MeuPluggy não representa o banco")
	assert.Equal(t, "Nubank", byID["nu-cc"].Institution)
	assert.Equal(t, "Banco Exemplo S.A.", byID["x-cc"].Institution)
	assert.Equal(t, "MeuPluggy", byID["only-cc"].Institution, "sem conta corrente não há como saber o banco")
	assert.Equal(t, "Bradesco", items[0].ConnectorName)
	assert.Equal(t, "Nubank", items[1].ConnectorName)
}

func TestCatalog_OwnedAccountResolvesMeuPluggyBank(t *testing.T) {
	c := application.NewCatalog(meuPluggyProvider(), []string{"i-nu"}, testutil.Discard)

	acc, err := c.OwnedAccount(context.Background(), "nu-cc")

	require.NoError(t, err)
	assert.Equal(t, "Nubank", acc.Institution)
	assert.Equal(t, "#820ad1", acc.InstitutionColor)
}

func TestCatalog_ItemsFromRequestCredentials(t *testing.T) {
	c := application.NewCatalog(provider(), []string{"nu"}, testutil.Discard)
	ctx := model.WithCredentials(context.Background(), model.PluggyCredentials{
		ClientID: "id", ClientSecret: "s", ItemIDs: []string{"itau"},
	})

	items, _, err := c.FetchAll(ctx)
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "itau", items[0].ID, "os items da requisição valem no lugar dos padrões")

	_, err = c.OwnedAccount(ctx, "nu-cc")
	assert.ErrorIs(t, err, interfaces.ErrNotFound, "conta de outro item não é desta pessoa")
}

func TestCatalog_UnknownItem(t *testing.T) {
	p := provider()
	p.GetItemFn = func(context.Context, string) (*model.Item, error) { return nil, interfaces.ErrNotFound }
	c := application.NewCatalog(p, []string{"abc"}, testutil.Discard)

	_, _, err := c.FetchAll(context.Background())

	assert.ErrorIs(t, err, interfaces.ErrUnknownItem)
	assert.Contains(t, err.Error(), "abc")
}
