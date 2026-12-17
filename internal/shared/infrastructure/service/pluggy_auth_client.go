package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"financeiro-api/internal/shared/domain/interfaces"
	"financeiro-api/internal/shared/domain/model"
	"financeiro-api/internal/shared/infrastructure/service/request"
)

const (
	// A apiKey da Pluggy vale 2 h. Renovamos 5 min antes para não usar uma chave no limite.
	pluggyKeyLifetime = 2 * time.Hour
	pluggyKeySkew     = 5 * time.Minute
)

// PluggyAuthClient decora um request.HTTPClient: faz POST /auth, guarda a apiKey em memória
// (uma por pessoa, pelas credenciais da requisição) e a envia em X-API-KEY.
// Em 401 descarta a chave e repete uma única vez. As credenciais nunca são gravadas nem logadas.
type PluggyAuthClient struct {
	inner    request.HTTPClient
	fallback model.PluggyCredentials // usadas quando a requisição não traz credenciais (testes)
	logger   *slog.Logger

	mu   sync.Mutex
	keys map[string]*tenantKey
	now  func() time.Time
}

type tenantKey struct {
	mu        sync.Mutex // um login por vez para a mesma pessoa
	apiKey    string
	expiresAt time.Time
}

var _ request.HTTPClient = (*PluggyAuthClient)(nil)

type PluggyAuthOption func(*PluggyAuthClient)

// WithPluggyAuthClock injeta o relógio, para o teste avançar o tempo sem dormir.
func WithPluggyAuthClock(now func() time.Time) PluggyAuthOption {
	return func(c *PluggyAuthClient) { c.now = now }
}

// NewPluggyAuthClient monta o cliente. clientID e clientSecret são o padrão para chamadas
// sem credenciais no contexto; vazios, essas chamadas falham com ErrNotConfigured.
func NewPluggyAuthClient(inner request.HTTPClient, clientID, clientSecret string, logger *slog.Logger, opts ...PluggyAuthOption) *PluggyAuthClient {
	c := &PluggyAuthClient{
		inner:    inner,
		fallback: model.PluggyCredentials{ClientID: clientID, ClientSecret: clientSecret},
		logger:   logger,
		keys:     map[string]*tenantKey{},
		now:      time.Now,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

type authCall func(apiKey string) (*request.Response, error)

func (c *PluggyAuthClient) Get(ctx context.Context, path string, headers map[string]string) (*request.Response, error) {
	return c.withAuth(ctx, func(apiKey string) (*request.Response, error) {
		return c.inner.Get(ctx, path, authHeaders(headers, apiKey))
	})
}

func (c *PluggyAuthClient) Post(ctx context.Context, path string, body any, headers map[string]string) (*request.Response, error) {
	return c.withAuth(ctx, func(apiKey string) (*request.Response, error) {
		return c.inner.Post(ctx, path, body, authHeaders(headers, apiKey))
	})
}

func (c *PluggyAuthClient) credentials(ctx context.Context) (model.PluggyCredentials, error) {
	creds, ok := model.CredentialsFrom(ctx)
	if !ok {
		creds = c.fallback
	}
	if creds.ClientID == "" || creds.ClientSecret == "" {
		return creds, interfaces.ErrNotConfigured
	}
	return creds, nil
}

func (c *PluggyAuthClient) slot(creds model.PluggyCredentials) *tenantKey {
	id := model.PluggyCredentials{ClientID: creds.ClientID, ClientSecret: creds.ClientSecret}.Key()
	c.mu.Lock()
	defer c.mu.Unlock()
	k, ok := c.keys[id]
	if !ok {
		k = &tenantKey{}
		c.keys[id] = k
	}
	return k
}

func (c *PluggyAuthClient) withAuth(ctx context.Context, call authCall) (*request.Response, error) {
	creds, err := c.credentials(ctx)
	if err != nil {
		return nil, err
	}
	k := c.slot(creds)
	apiKey, err := c.accessKey(ctx, k, creds)
	if err != nil {
		return nil, err
	}
	resp, err := call(apiKey)
	if err != nil || resp.StatusCode != http.StatusUnauthorized {
		return resp, err
	}
	c.logger.WarnContext(ctx, "pluggy recusou a apiKey (401); renovando")
	k.invalidate(apiKey) // 401: descarta a chave usada e repete uma única vez
	if apiKey, err = c.accessKey(ctx, k, creds); err != nil {
		return nil, err
	}
	return call(apiKey)
}

func (c *PluggyAuthClient) accessKey(ctx context.Context, k *tenantKey, creds model.PluggyCredentials) (string, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.apiKey != "" && c.now().Before(k.expiresAt) {
		return k.apiKey, nil
	}
	resp, err := c.inner.Post(ctx, "/auth", map[string]string{
		"clientId":     creds.ClientID,
		"clientSecret": creds.ClientSecret,
	}, nil)
	if err != nil {
		return "", fmt.Errorf("pluggy auth: %w", err)
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden ||
		resp.StatusCode == http.StatusBadRequest {
		return "", fmt.Errorf("pluggy auth: status %d: %w", resp.StatusCode, interfaces.ErrInvalidCredentials)
	}
	if !resp.IsSuccess() {
		// não logamos o corpo: ele pode ecoar o clientId
		return "", fmt.Errorf("pluggy auth: status %d: %w", resp.StatusCode, interfaces.ErrProvider)
	}
	var out struct {
		APIKey string `json:"apiKey"`
	}
	if err := resp.Decode(&out); err != nil || out.APIKey == "" {
		return "", errors.New("pluggy auth: resposta sem apiKey")
	}
	k.apiKey = out.APIKey
	k.expiresAt = c.now().Add(pluggyKeyLifetime - pluggyKeySkew)
	return k.apiKey, nil
}

func (k *tenantKey) invalidate(apiKey string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.apiKey == apiKey { // outra goroutine pode já ter renovado
		k.apiKey = ""
	}
}

func authHeaders(headers map[string]string, apiKey string) map[string]string {
	out := make(map[string]string, len(headers)+1)
	for k, v := range headers {
		out[k] = v
	}
	out["X-API-KEY"] = apiKey
	return out
}
