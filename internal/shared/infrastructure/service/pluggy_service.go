package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"financeiro-api/internal/shared/domain/enum"
	"financeiro-api/internal/shared/domain/interfaces"
	"financeiro-api/internal/shared/domain/model"
	"financeiro-api/internal/shared/infrastructure/service/request"
)

// PluggyService implementa IOpenFinanceService sobre a API da Pluggy.
// O http recebido já deve estar decorado com o PluggyAuthClient.
type PluggyService struct {
	http   request.HTTPClient
	logger *slog.Logger
}

func NewPluggyService(http request.HTTPClient, logger *slog.Logger) interfaces.IOpenFinanceService {
	return &PluggyService{http: http, logger: logger}
}

// ---- formatos da Pluggy (só desta camada) ----

type pluggyPage[T any] struct {
	Page       int `json:"page"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
	Results    []T `json:"results"`
}

type pluggyItem struct {
	ID        string `json:"id"`
	Status    string `json:"status"`
	UpdatedAt string `json:"lastUpdatedAt"`
	Connector struct {
		ID           int    `json:"id"`
		Name         string `json:"name"`
		ImageURL     string `json:"imageUrl"`
		PrimaryColor string `json:"primaryColor"`
	} `json:"connector"`
}

type pluggyAccount struct {
	ID           string            `json:"id"`
	ItemID       string            `json:"itemId"`
	Type         string            `json:"type"`
	Subtype      string            `json:"subtype"`
	Name         string            `json:"name"`
	MarketingNm  *string           `json:"marketingName"`
	Number       string            `json:"number"`
	Balance      float64           `json:"balance"`
	CurrencyCode string            `json:"currencyCode"`
	CreditData   *pluggyCreditData `json:"creditData"`
	BankData     *struct {
		TransferNumber string `json:"transferNumber"`
	} `json:"bankData"`
}

type pluggyCreditData struct {
	Brand                *string  `json:"brand"`
	CreditLimit          *float64 `json:"creditLimit"`
	AvailableCreditLimit *float64 `json:"availableCreditLimit"`
	MinimumPayment       *float64 `json:"minimumPayment"`
	BalanceDueDate       *string  `json:"balanceDueDate"`
	BalanceCloseDate     *string  `json:"balanceCloseDate"`
}

type pluggyBill struct {
	ID                      string   `json:"id"`
	DueDate                 string   `json:"dueDate"`
	BillClosingDate         *string  `json:"billClosingDate"`
	TotalAmount             float64  `json:"totalAmount"`
	TotalAmountCurrencyCode string   `json:"totalAmountCurrencyCode"`
	MinimumPaymentAmount    *float64 `json:"minimumPaymentAmount"`
}

type pluggyTransaction struct {
	ID           string  `json:"id"`
	AccountID    string  `json:"accountId"`
	Date         string  `json:"date"`
	Description  string  `json:"description"`
	Amount       float64 `json:"amount"`
	CurrencyCode string  `json:"currencyCode"`
	Category     *string `json:"category"`
	CategoryID   *string `json:"categoryId"`
	Type         string  `json:"type"`
	Status       string  `json:"status"`
	Merchant     *struct {
		Name         string `json:"name"`
		BusinessName string `json:"businessName"`
		CNPJ         string `json:"cnpj"`
	} `json:"merchant"`
	DescriptionRaw *string  `json:"descriptionRaw"`
	Balance        *float64 `json:"balance"`
	OperationType  *string  `json:"operationType"`
	PaymentData    *struct {
		PaymentMethod   *string      `json:"paymentMethod"`
		ReferenceNumber *string      `json:"referenceNumber"`
		Reason          *string      `json:"reason"`
		Payer           *pluggyParty `json:"payer"`
		Receiver        *pluggyParty `json:"receiver"`
	} `json:"paymentData"`
	CreditCardMetadata *struct {
		BillID            *string  `json:"billId"`
		InstallmentNumber *int     `json:"installmentNumber"`
		TotalInstallments *int     `json:"totalInstallments"`
		CardNumber        *string  `json:"cardNumber"`
		TotalAmount       *float64 `json:"totalAmount"`
		PurchaseDate      *string  `json:"purchaseDate"`
	} `json:"creditCardMetadata"`
}

type pluggyParty struct {
	Name           *string `json:"name"`
	BranchNumber   *string `json:"branchNumber"`
	AccountNumber  *string `json:"accountNumber"`
	RoutingNumber  *string `json:"routingNumber"`
	DocumentNumber *struct {
		Type  *string `json:"type"`
		Value *string `json:"value"`
	} `json:"documentNumber"`
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

func toParty(p *pluggyParty) model.Party {
	if p == nil {
		return model.Party{}
	}
	out := model.Party{Name: str(p.Name), Bank: str(p.RoutingNumber), Branch: str(p.BranchNumber), Account: str(p.AccountNumber)}
	if d := p.DocumentNumber; d != nil {
		out.DocType = str(d.Type)
		out.DocValue = str(d.Value)
	}
	return out
}

type pluggyCategory struct {
	ID                    string  `json:"id"`
	Description           string  `json:"description"`
	DescriptionTranslated *string `json:"descriptionTranslated"`
	ParentID              *string `json:"parentId"`
}

type pluggyCursorPage struct {
	Results []pluggyTransaction `json:"results"`
	Next    *string             `json:"next"`
}

// ---- métodos ----

func (s *PluggyService) GetItem(ctx context.Context, itemID string) (*model.Item, error) {
	var it pluggyItem
	if err := s.getJSON(ctx, "/items/"+url.PathEscape(itemID), &it); err != nil {
		return nil, err
	}
	return &model.Item{
		ID:            it.ID,
		ConnectorID:   it.Connector.ID,
		ConnectorName: it.Connector.Name,
		ImageURL:      it.Connector.ImageURL,
		PrimaryColor:  hexColor(it.Connector.PrimaryColor),
		Status:        it.Status,
		LastUpdatedAt: parseTimePtr(&it.UpdatedAt),
	}, nil
}

func (s *PluggyService) ListAccounts(ctx context.Context, itemID string) ([]model.Account, error) {
	var out []model.Account
	for page := 1; ; page++ {
		q := url.Values{"itemId": {itemID}, "page": {fmt.Sprint(page)}}
		var p pluggyPage[pluggyAccount]
		if err := s.getJSON(ctx, "/accounts?"+q.Encode(), &p); err != nil {
			return nil, err
		}
		for _, a := range p.Results {
			out = append(out, toAccount(a))
		}
		if page >= p.TotalPages {
			return out, nil
		}
	}
}

func (s *PluggyService) GetAccount(ctx context.Context, accountID string) (*model.Account, error) {
	var a pluggyAccount
	if err := s.getJSON(ctx, "/accounts/"+url.PathEscape(accountID), &a); err != nil {
		return nil, err
	}
	acc := toAccount(a)
	return &acc, nil
}

func (s *PluggyService) ListBills(ctx context.Context, accountID string) ([]model.CreditCardBill, error) {
	var out []model.CreditCardBill
	for page := 1; ; page++ {
		q := url.Values{"accountId": {accountID}, "page": {fmt.Sprint(page)}}
		var p pluggyPage[pluggyBill]
		if err := s.getJSON(ctx, "/bills?"+q.Encode(), &p); err != nil {
			return nil, err
		}
		for _, b := range p.Results {
			due := parseTimePtr(&b.DueDate)
			bill := model.CreditCardBill{
				ID:                   b.ID,
				AccountID:            accountID,
				ClosingDate:          parseTimePtr(b.BillClosingDate),
				TotalAmount:          b.TotalAmount,
				MinimumPaymentAmount: b.MinimumPaymentAmount,
				CurrencyCode:         b.TotalAmountCurrencyCode,
			}
			if due != nil {
				bill.DueDate = *due
			}
			out = append(out, bill)
		}
		if page >= p.TotalPages {
			return out, nil
		}
	}
}

// ListTransactions usa o endpoint por cursor (/v2/transactions).
func (s *PluggyService) ListTransactions(ctx context.Context, accountID string, from, to time.Time) ([]model.Transaction, error) {
	q := url.Values{
		"accountId": {accountID},
		"dateFrom":  {from.Format(time.DateOnly)},
		"dateTo":    {to.Format(time.DateOnly)},
	}
	var out []model.Transaction
	for {
		var p pluggyCursorPage
		if err := s.getJSON(ctx, "/v2/transactions?"+q.Encode(), &p); err != nil {
			return nil, err
		}
		for _, t := range p.Results {
			out = append(out, toTransaction(t))
		}
		after := nextCursor(p.Next)
		if after == "" {
			return out, nil
		}
		q.Set("after", after)
	}
}

// ListCategories devolve a árvore de categorias, com o nome em português quando houver.
func (s *PluggyService) ListCategories(ctx context.Context) ([]model.Category, error) {
	var out []model.Category
	for page := 1; ; page++ {
		q := url.Values{"page": {fmt.Sprint(page)}, "pageSize": {"500"}}
		var p pluggyPage[pluggyCategory]
		if err := s.getJSON(ctx, "/categories?"+q.Encode(), &p); err != nil {
			return nil, err
		}
		for _, c := range p.Results {
			cat := model.Category{ID: c.ID, Name: c.Description}
			if c.DescriptionTranslated != nil && *c.DescriptionTranslated != "" {
				cat.Name = *c.DescriptionTranslated
			}
			if c.ParentID != nil {
				cat.ParentID = *c.ParentID
			}
			out = append(out, cat)
		}
		if page >= p.TotalPages {
			return out, nil
		}
	}
}

// getJSON faz o GET, traduz status em erros do domínio e decodifica.
func (s *PluggyService) getJSON(ctx context.Context, path string, out any) error {
	resp, err := s.http.Get(ctx, path, nil)
	if errors.Is(err, interfaces.ErrNotConfigured) || errors.Is(err, interfaces.ErrInvalidCredentials) {
		return err
	}
	if err != nil {
		s.logger.ErrorContext(ctx, "erro ao chamar a pluggy", slog.String("path", stripQuery(path)), slog.String("error", err.Error()))
		return fmt.Errorf("%w: %v", interfaces.ErrProvider, err)
	}
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return interfaces.ErrNotFound
	case !resp.IsSuccess():
		s.logger.ErrorContext(ctx, "pluggy respondeu com erro", slog.String("path", stripQuery(path)), slog.Int("status", resp.StatusCode))
		return fmt.Errorf("%w: status %d", interfaces.ErrProvider, resp.StatusCode)
	}
	if err := resp.Decode(out); err != nil {
		return fmt.Errorf("%w: %v", interfaces.ErrProvider, err)
	}
	return nil
}

// ---- conversões ----

func toAccount(a pluggyAccount) model.Account {
	name := strings.TrimSpace(a.Name)
	if a.MarketingNm != nil && *a.MarketingNm != "" {
		name = strings.TrimSpace(*a.MarketingNm)
	}
	acc := model.Account{
		ID:           a.ID,
		ItemID:       a.ItemID,
		Name:         name,
		Number:       a.Number,
		Type:         enum.AccountType(a.Type),
		Subtype:      enum.AccountSubtype(a.Subtype),
		Balance:      a.Balance,
		CurrencyCode: a.CurrencyCode,
	}
	if bd := a.BankData; bd != nil {
		// transferNumber vem como "COMPE/agência/conta": o código antes da primeira barra identifica o banco.
		if code, _, ok := strings.Cut(bd.TransferNumber, "/"); ok {
			acc.BankCode = strings.TrimSpace(code)
		}
	}
	if cd := a.CreditData; cd != nil {
		acc.Credit = &model.CreditData{
			CreditLimit:          cd.CreditLimit,
			AvailableCreditLimit: cd.AvailableCreditLimit,
			MinimumPayment:       cd.MinimumPayment,
			BalanceDueDate:       parseTimePtr(cd.BalanceDueDate),
			BalanceCloseDate:     parseTimePtr(cd.BalanceCloseDate),
		}
		if cd.Brand != nil {
			acc.Credit.Brand = *cd.Brand
		}
	}
	return acc
}

func toTransaction(t pluggyTransaction) model.Transaction {
	tx := model.Transaction{
		ID:           t.ID,
		AccountID:    t.AccountID,
		Description:  t.Description,
		Amount:       t.Amount,
		CurrencyCode: t.CurrencyCode,
		Type:         t.Type,
		Status:       t.Status,
	}
	if d := parseTimePtr(&t.Date); d != nil {
		tx.Date = *d
	}
	if t.Category != nil {
		tx.Category = *t.Category
	}
	if t.CategoryID != nil {
		tx.CategoryID = *t.CategoryID
	}
	if m := t.CreditCardMetadata; m != nil {
		if m.BillID != nil {
			tx.BillID = *m.BillID
		}
		if m.InstallmentNumber != nil {
			tx.InstallmentNumber = *m.InstallmentNumber
		}
		if m.TotalInstallments != nil {
			tx.TotalInstallments = *m.TotalInstallments
		}
		if m.CardNumber != nil {
			tx.CardLast4 = last4Digits(*m.CardNumber)
		}
		if m.TotalAmount != nil {
			tx.PurchaseTotal = *m.TotalAmount
		}
		tx.PurchaseDate = parseTimePtr(m.PurchaseDate)
	}
	if mc := t.Merchant; mc != nil {
		tx.MerchantName = strings.TrimSpace(mc.Name)
		if tx.MerchantName == "" {
			tx.MerchantName = strings.TrimSpace(mc.BusinessName)
		}
		tx.MerchantCNPJ = strings.TrimSpace(mc.CNPJ)
	}
	tx.DescriptionRaw = str(t.DescriptionRaw)
	tx.Balance = t.Balance
	tx.OperationType = str(t.OperationType)
	if pd := t.PaymentData; pd != nil {
		tx.PaymentMethod = str(pd.PaymentMethod)
		tx.ReferenceNumber = str(pd.ReferenceNumber)
		tx.Reason = str(pd.Reason)
		tx.Payer = toParty(pd.Payer)
		tx.Receiver = toParty(pd.Receiver)
	}
	return tx
}

// last4Digits devolve os 4 últimos dígitos do número (mascarado ou não). Com menos de 4 dígitos, vazio.
func last4Digits(number string) string {
	digits := make([]byte, 0, len(number))
	for i := 0; i < len(number); i++ {
		if number[i] >= '0' && number[i] <= '9' {
			digits = append(digits, number[i])
		}
	}
	if len(digits) < 4 {
		return ""
	}
	return string(digits[len(digits)-4:])
}

// hexColor garante o # na cor que a Pluggy manda sem ele ("820ad1" vira "#820ad1").
func hexColor(c string) string {
	c = strings.TrimSpace(c)
	if c == "" || strings.HasPrefix(c, "#") {
		return c
	}
	return "#" + c
}

// parseTimePtr aceita os formatos de data que a Pluggy devolve. Vazio ou inválido vira nil.
func parseTimePtr(raw *string) *time.Time {
	if raw == nil || *raw == "" {
		return nil
	}
	for _, layout := range []string{time.RFC3339Nano, time.DateOnly} {
		if t, err := time.Parse(layout, *raw); err == nil {
			return &t
		}
	}
	return nil
}

// nextCursor extrai o valor de after do campo next, venha ele como query string, caminho ou valor puro.
func nextCursor(next *string) string {
	if next == nil || *next == "" {
		return ""
	}
	if u, err := url.Parse(*next); err == nil {
		if after := u.Query().Get("after"); after != "" {
			return after
		}
		if q, err := url.ParseQuery(*next); err == nil && q.Get("after") != "" {
			return q.Get("after")
		}
	}
	return *next
}

func stripQuery(path string) string {
	if u, err := url.Parse(path); err == nil {
		return u.Path
	}
	return path
}
