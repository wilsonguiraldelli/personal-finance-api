package service_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"financeiro-api/internal/shared/infrastructure/service"
	"financeiro-api/internal/shared/infrastructure/service/request"
)

var discard = slog.New(slog.NewTextHandler(io.Discard, nil))

// fakePluggy emite key-1, key-2... em POST /auth e só aceita a chave vigente.
type fakePluggy struct {
	logins    atomic.Int32
	calls     atomic.Int32
	mu        sync.Mutex
	current   string
	always401 bool
}

func (f *fakePluggy) handler(t *testing.T) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/auth" {
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["clientId"] != "id" || body["clientSecret"] != "secret" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			n := f.logins.Add(1)
			f.mu.Lock()
			f.current = fmt.Sprintf("key-%d", n)
			f.mu.Unlock()
			fmt.Fprintf(w, `{"apiKey":%q}`, f.current)
			return
		}
		f.calls.Add(1)
		f.mu.Lock()
		ok := r.Header.Get("X-API-KEY") == f.current && !f.always401
		f.mu.Unlock()
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`{"ok":true}`))
	})
}

func (f *fakePluggy) revoke() {
	f.mu.Lock()
	f.current = "revogada"
	f.mu.Unlock()
}

func newAuthClient(srvURL string, opts ...service.PluggyAuthOption) *service.PluggyAuthClient {
	base := request.NewClient(request.WithBaseURL(srvURL))
	return service.NewPluggyAuthClient(base, "id", "secret", discard, opts...)
}

func TestPluggyAuth_ReusesKey(t *testing.T) {
	f := &fakePluggy{}
	srv := httptest.NewServer(f.handler(t))
	defer srv.Close()
	c := newAuthClient(srv.URL)

	for range 3 {
		resp, err := c.Get(context.Background(), "/accounts", nil)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	}
	assert.EqualValues(t, 1, f.logins.Load())
}

func TestPluggyAuth_ConcurrentCallsLoginOnce(t *testing.T) {
	f := &fakePluggy{}
	srv := httptest.NewServer(f.handler(t))
	defer srv.Close()
	c := newAuthClient(srv.URL)

	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = c.Get(context.Background(), "/accounts", nil)
		}()
	}
	wg.Wait()
	assert.EqualValues(t, 1, f.logins.Load())
}

func TestPluggyAuth_RenewsAfterExpiry(t *testing.T) {
	f := &fakePluggy{}
	srv := httptest.NewServer(f.handler(t))
	defer srv.Close()
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	c := newAuthClient(srv.URL, service.WithPluggyAuthClock(func() time.Time { return now }))

	_, _ = c.Get(context.Background(), "/a", nil)
	now = now.Add(2 * time.Hour) // passou da validade de 2 h
	_, _ = c.Get(context.Background(), "/a", nil)

	assert.EqualValues(t, 2, f.logins.Load())
}

func TestPluggyAuth_RetriesOnceOn401(t *testing.T) {
	f := &fakePluggy{}
	srv := httptest.NewServer(f.handler(t))
	defer srv.Close()
	c := newAuthClient(srv.URL)

	_, _ = c.Get(context.Background(), "/a", nil)
	f.revoke()
	resp, err := c.Get(context.Background(), "/a", nil)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.EqualValues(t, 2, f.logins.Load())
}

func TestPluggyAuth_Persistent401DoesNotLoop(t *testing.T) {
	f := &fakePluggy{always401: true}
	srv := httptest.NewServer(f.handler(t))
	defer srv.Close()
	c := newAuthClient(srv.URL)

	resp, err := c.Get(context.Background(), "/a", nil)

	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	assert.EqualValues(t, 2, f.calls.Load())
}

func TestPluggyAuth_BadCredentials(t *testing.T) {
	f := &fakePluggy{}
	srv := httptest.NewServer(f.handler(t))
	defer srv.Close()
	base := request.NewClient(request.WithBaseURL(srv.URL))
	c := service.NewPluggyAuthClient(base, "id", "errado", discard)

	_, err := c.Get(context.Background(), "/a", nil)

	assert.ErrorContains(t, err, "pluggy auth: status 401")
}
