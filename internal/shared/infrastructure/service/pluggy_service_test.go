package service_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"financeiro-api/internal/shared/domain/enum"
	"financeiro-api/internal/shared/domain/interfaces"
	"financeiro-api/internal/shared/infrastructure/service"
	"financeiro-api/internal/shared/infrastructure/service/request"
)

// Respostas no formato da API da Pluggy (exemplos reduzidos da documentação).
func fakePluggyAPI(t *testing.T) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/item-1", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"id":"item-1","status":"UPDATED","lastUpdatedAt":"2026-12-13T08:00:00.000Z","connector":{"id":601,"name":"Nubank","imageUrl":"https://cdn.pluggy.ai/assets/connector-icons/nubank.svg","primaryColor":"820ad1"}}`))
	})
	mux.HandleFunc("GET /accounts", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "item-1", r.URL.Query().Get("itemId"))
		if r.URL.Query().Get("page") == "2" {
			w.Write([]byte(`{"page":2,"total":2,"totalPages":2,"results":[
				{"id":"cc-1","itemId":"item-1","type":"CREDIT","subtype":"CREDIT_CARD","name":"Mastercard","marketingName":"Ultravioleta","number":"1234","balance":1500.5,"currencyCode":"BRL",
				 "creditData":{"brand":"MASTERCARD","creditLimit":10000,"availableCreditLimit":8499.5,"minimumPayment":null,"balanceDueDate":"2026-12-20T00:00:00.000Z","balanceCloseDate":null}}]}`))
			return
		}
		w.Write([]byte(`{"page":1,"total":2,"totalPages":2,"results":[
			{"id":"acc-1","itemId":"item-1","type":"BANK","subtype":"CHECKING_ACCOUNT","name":"Conta","number":"0001/12345-0","balance":2300.1,"currencyCode":"BRL","bankData":{"transferNumber":"260/0001/12345-0"},"creditData":null}]}`))
	})
	mux.HandleFunc("GET /accounts/missing", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	mux.HandleFunc("GET /bills", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"page":1,"total":1,"totalPages":1,"results":[
			{"id":"bill-1","dueDate":"2026-11-20T00:00:00.000Z","billClosingDate":"2026-11-13","totalAmount":980.75,"totalAmountCurrencyCode":"BRL","minimumPaymentAmount":147.11,"financeCharges":[],"payments":[]}]}`))
	})
	mux.HandleFunc("GET /v2/transactions", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "2026-11-01", q.Get("dateFrom"))
		assert.Equal(t, "2026-11-30", q.Get("dateTo"))
		if q.Get("after") == "" {
			w.Write([]byte(`{"results":[{"id":"t1","accountId":"cc-1","date":"2026-11-05T00:00:00.000Z","description":"Mercado","amount":120.5,"currencyCode":"BRL","category":"Groceries","categoryId":"08010000","type":"DEBIT","status":"POSTED",
				"merchant":{"name":"Supermercado Bom Preço","businessName":"BOM PRECO LTDA","cnpj":"12345678000199"},
				"creditCardMetadata":{"billId":"bill-1","cardNumber":"************1234","installmentNumber":2,"totalInstallments":3,"totalAmount":361.5,"purchaseDate":"2026-10-05T00:00:00.000Z"}}],
				"next":"?accountId=cc-1&dateFrom=2026-11-01&dateTo=2026-11-30&after=cursor-2"}`))
			return
		}
		assert.Equal(t, "cursor-2", q.Get("after"))
		w.Write([]byte(`{"results":[{"id":"t2","accountId":"cc-1","date":"2026-11-02T00:00:00.000Z","description":"Uber","amount":30,"currencyCode":"BRL","category":null,"type":"DEBIT","status":"POSTED"}],"next":null}`))
	})
	mux.HandleFunc("GET /categories", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "500", r.URL.Query().Get("pageSize"))
		w.Write([]byte(`{"page":1,"total":2,"totalPages":1,"results":[
			{"id":"08000000","description":"Food and drinks","descriptionTranslated":"Alimentação"},
			{"id":"08010000","description":"Groceries","descriptionTranslated":"Supermercado","parentId":"08000000","parentDescription":"Food and drinks"}]}`))
	})
	mux.HandleFunc("GET /items/down", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	return httptest.NewServer(mux)
}

func newPluggyService(url string) interfaces.IOpenFinanceService {
	return service.NewPluggyService(request.NewClient(request.WithBaseURL(url)), discard)
}

func TestPluggyService_GetItem(t *testing.T) {
	srv := fakePluggyAPI(t)
	defer srv.Close()

	item, err := newPluggyService(srv.URL).GetItem(context.Background(), "item-1")

	require.NoError(t, err)
	assert.Equal(t, "Nubank", item.ConnectorName)
	require.NotNil(t, item.LastUpdatedAt)
}

func TestGetItem_ConnectorImageAndColor(t *testing.T) {
	srv := fakePluggyAPI(t)
	defer srv.Close()

	item, err := newPluggyService(srv.URL).GetItem(context.Background(), "item-1")

	require.NoError(t, err)
	assert.Equal(t, "https://cdn.pluggy.ai/assets/connector-icons/nubank.svg", item.ImageURL)
	assert.Equal(t, "#820ad1", item.PrimaryColor)
	assert.Equal(t, 601, item.ConnectorID)
}

func TestPluggyService_ListAccounts_PaginatesAndMaps(t *testing.T) {
	srv := fakePluggyAPI(t)
	defer srv.Close()

	accounts, err := newPluggyService(srv.URL).ListAccounts(context.Background(), "item-1")

	require.NoError(t, err)
	require.Len(t, accounts, 2)
	assert.Equal(t, enum.AccountTypeBank, accounts[0].Type)
	assert.Nil(t, accounts[0].Credit)
	assert.Equal(t, "260", accounts[0].BankCode)
	assert.Empty(t, accounts[1].BankCode)
	card := accounts[1]
	assert.True(t, card.IsCreditCard())
	assert.Equal(t, "Ultravioleta", card.Name)
	assert.Equal(t, 1500.5, card.Balance)
	require.NotNil(t, card.Credit)
	assert.Equal(t, 10000.0, *card.Credit.CreditLimit)
	assert.Nil(t, card.Credit.MinimumPayment)
	assert.Equal(t, "2026-12-20", card.Credit.BalanceDueDate.Format(time.DateOnly))
}

func TestPluggyService_ListBills(t *testing.T) {
	srv := fakePluggyAPI(t)
	defer srv.Close()

	bills, err := newPluggyService(srv.URL).ListBills(context.Background(), "cc-1")

	require.NoError(t, err)
	require.Len(t, bills, 1)
	assert.Equal(t, 980.75, bills[0].TotalAmount)
	assert.Equal(t, "2026-11-20", bills[0].DueDate.Format(time.DateOnly))
	assert.Equal(t, "2026-11-13", bills[0].ClosingDate.Format(time.DateOnly))
}

func TestPluggyService_ListTransactions_FollowsCursor(t *testing.T) {
	srv := fakePluggyAPI(t)
	defer srv.Close()
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)

	txs, err := newPluggyService(srv.URL).ListTransactions(context.Background(), "cc-1", from, to)

	require.NoError(t, err)
	require.Len(t, txs, 2)
	assert.Equal(t, "bill-1", txs[0].BillID)
	assert.Equal(t, 2, txs[0].InstallmentNumber)
	assert.Equal(t, "08010000", txs[0].CategoryID)
	assert.Equal(t, "", txs[1].Category)
	assert.Equal(t, "1234", txs[0].CardLast4)
	assert.Equal(t, "", txs[1].CardLast4)
	assert.Equal(t, 361.5, txs[0].PurchaseTotal)
	require.NotNil(t, txs[0].PurchaseDate)
	assert.Equal(t, "2026-10-05", txs[0].PurchaseDate.Format(time.DateOnly))
	assert.Equal(t, "Supermercado Bom Preço", txs[0].MerchantName)
	assert.Equal(t, "12345678000199", txs[0].MerchantCNPJ)
	assert.Nil(t, txs[1].PurchaseDate)
	assert.Empty(t, txs[1].MerchantName)
}

func TestPluggyService_ListCategories_UsesPortugueseNames(t *testing.T) {
	srv := fakePluggyAPI(t)
	defer srv.Close()

	cats, err := newPluggyService(srv.URL).ListCategories(context.Background())

	require.NoError(t, err)
	require.Len(t, cats, 2)
	assert.Equal(t, "Alimentação", cats[0].Name)
	assert.Equal(t, "", cats[0].ParentID)
	assert.Equal(t, "Supermercado", cats[1].Name)
	assert.Equal(t, "08000000", cats[1].ParentID)
}

func TestPluggyService_StatusToDomainErrors(t *testing.T) {
	srv := fakePluggyAPI(t)
	defer srv.Close()
	s := newPluggyService(srv.URL)

	_, err := s.GetAccount(context.Background(), "missing")
	assert.True(t, errors.Is(err, interfaces.ErrNotFound))

	_, err = s.GetItem(context.Background(), "down")
	assert.True(t, errors.Is(err, interfaces.ErrProvider))
}
