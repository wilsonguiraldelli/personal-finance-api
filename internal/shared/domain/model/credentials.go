package model

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// PluggyCredentials são as credenciais da Pluggy de quem usa o app. Chegam em cada requisição,
// em cabeçalhos (HTTPS), e nunca são gravadas no backend.
type PluggyCredentials struct {
	ClientID     string
	ClientSecret string
	ItemIDs      []string
	OwnCards     []string // finais dos cartões do titular (opcional)
}

// Key identifica a pessoa nos caches em memória sem guardar o secret em claro.
func (c PluggyCredentials) Key() string {
	sum := sha256.Sum256([]byte(c.ClientID + "\x00" + c.ClientSecret + "\x00" + strings.Join(c.ItemIDs, ",")))
	return hex.EncodeToString(sum[:16])
}

type credentialsKey struct{}

func WithCredentials(ctx context.Context, c PluggyCredentials) context.Context {
	return context.WithValue(ctx, credentialsKey{}, c)
}

// CredentialsFrom devolve as credenciais da requisição (ok=false fora de uma requisição do app).
func CredentialsFrom(ctx context.Context) (PluggyCredentials, bool) {
	c, ok := ctx.Value(credentialsKey{}).(PluggyCredentials)
	return c, ok
}

// TenantKey é a Key das credenciais da requisição, ou "" sem credenciais.
func TenantKey(ctx context.Context) string {
	if c, ok := CredentialsFrom(ctx); ok {
		return c.Key()
	}
	return ""
}
