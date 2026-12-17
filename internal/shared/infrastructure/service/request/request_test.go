package request_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"financeiro-api/internal/shared/infrastructure/service/request"
)

func TestClient_Get_SendsDefaultAndCallHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"a":%q,"b":%q,"path":%q}`, r.Header.Get("X-A"), r.Header.Get("X-B"), r.URL.RequestURI())
	}))
	defer srv.Close()
	c := request.NewClient(request.WithBaseURL(srv.URL+"/"), request.WithHeader("X-A", "1"), request.WithHeader("X-B", "client"))

	resp, err := c.Get(context.Background(), "/x?y=1", map[string]string{"X-B": "call"})

	require.NoError(t, err)
	assert.True(t, resp.IsSuccess())
	assert.JSONEq(t, `{"a":"1","b":"call","path":"/x?y=1"}`, string(resp.Body))
}

func TestClient_Post_EncodesJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		w.Write(body)
	}))
	defer srv.Close()
	c := request.NewClient(request.WithBaseURL(srv.URL))

	resp, err := c.Post(context.Background(), "/auth", map[string]string{"k": "v"}, nil)

	require.NoError(t, err)
	var out map[string]string
	require.NoError(t, resp.Decode(&out))
	assert.Equal(t, "v", out["k"])
}

func TestClient_NotFoundIsNotError(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()

	resp, err := request.NewClient(request.WithBaseURL(srv.URL)).Get(context.Background(), "/nada", nil)

	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.False(t, resp.IsSuccess())
}

func TestClient_RespectsContextDeadline(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := request.NewClient(request.WithBaseURL(srv.URL)).Get(ctx, "/lento", nil)

	assert.True(t, errors.Is(err, context.DeadlineExceeded), "err = %v", err)
}
