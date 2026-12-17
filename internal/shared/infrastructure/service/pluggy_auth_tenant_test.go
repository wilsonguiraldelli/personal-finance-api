package service_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"financeiro-api/internal/shared/domain/interfaces"
	"financeiro-api/internal/shared/domain/model"
	"financeiro-api/internal/shared/infrastructure/service"
	"financeiro-api/internal/shared/infrastructure/service/request"
)

// multiPluggy aceita vários clientes (secret = "s-" + clientId) e qualquer chave que emitiu.
type multiPluggy struct {
	mu     sync.Mutex
	logins map[string]int
	keys   map[string]string // apiKey -> clientId
}

func (f *multiPluggy) handler() http.Handler {
	f.logins = map[string]int{}
	f.keys = map[string]string{}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.URL.Path == "/auth" {
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["clientSecret"] != "s-"+body["clientId"] {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			f.logins[body["clientId"]]++
			key := fmt.Sprintf("%s-key-%d", body["clientId"], f.logins[body["clientId"]])
			f.keys[key] = body["clientId"]
			fmt.Fprintf(w, `{"apiKey":%q}`, key)
			return
		}
		owner, ok := f.keys[r.Header.Get("X-API-KEY")]
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, `{"owner":%q}`, owner)
	})
}

func ctxFor(clientID, secret string) context.Context {
	return model.WithCredentials(context.Background(), model.PluggyCredentials{
		ClientID: clientID, ClientSecret: secret, ItemIDs: []string{"i"},
	})
}

func TestPluggyAuth_OneKeyPerPerson(t *testing.T) {
	f := &multiPluggy{}
	srv := httptest.NewServer(f.handler())
	defer srv.Close()
	c := service.NewPluggyAuthClient(request.NewClient(request.WithBaseURL(srv.URL)), "", "", discard)

	for range 2 {
		for _, who := range []string{"ana", "bia"} {
			resp, err := c.Get(ctxFor(who, "s-"+who), "/accounts", nil)
			require.NoError(t, err)
			var out map[string]string
			require.NoError(t, resp.Decode(&out))
			assert.Equal(t, who, out["owner"], "cada pessoa usa a própria chave")
		}
	}
	assert.Equal(t, map[string]int{"ana": 1, "bia": 1}, f.logins)
}

func TestPluggyAuth_InvalidAndMissingCredentials(t *testing.T) {
	f := &multiPluggy{}
	srv := httptest.NewServer(f.handler())
	defer srv.Close()
	c := service.NewPluggyAuthClient(request.NewClient(request.WithBaseURL(srv.URL)), "", "", discard)

	_, err := c.Get(ctxFor("ana", "errado"), "/accounts", nil)
	assert.ErrorIs(t, err, interfaces.ErrInvalidCredentials)

	_, err = c.Get(context.Background(), "/accounts", nil)
	assert.ErrorIs(t, err, interfaces.ErrNotConfigured)
}
