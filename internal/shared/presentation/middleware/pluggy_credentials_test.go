package middleware_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"financeiro-api/internal/shared/domain/model"
	"financeiro-api/internal/shared/presentation/middleware"
	"financeiro-api/internal/shared/testutil"
)

func credsApp(seen *model.PluggyCredentials) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler(testutil.Discard)})
	app.Use(middleware.PluggyCredentials())
	app.Get("/x", func(c *fiber.Ctx) error {
		*seen, _ = model.CredentialsFrom(c.UserContext())
		return c.SendStatus(http.StatusNoContent)
	})
	return app
}

func call(t *testing.T, app *fiber.App, headers map[string]string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := app.Test(req)
	require.NoError(t, err)
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	msg, _ := body["message"].(string)
	return resp.StatusCode, msg
}

func TestPluggyCredentials(t *testing.T) {
	var seen model.PluggyCredentials
	app := credsApp(&seen)
	ok := map[string]string{
		"X-Pluggy-Client-Id":     "cid",
		"X-Pluggy-Client-Secret": "sec",
		"X-Pluggy-Item-Ids":      " a , b ,",
		"X-Own-Card-Numbers":     "5623,6071",
	}

	status, _ := call(t, app, ok)
	assert.Equal(t, http.StatusNoContent, status)
	assert.Equal(t, model.PluggyCredentials{
		ClientID: "cid", ClientSecret: "sec", ItemIDs: []string{"a", "b"}, OwnCards: []string{"5623", "6071"},
	}, seen)

	status, msg := call(t, app, map[string]string{})
	assert.Equal(t, http.StatusPreconditionRequired, status, "sem credenciais: app precisa configurar")
	assert.Contains(t, msg, "Configure a Pluggy")

	noItems := map[string]string{"X-Pluggy-Client-Id": "cid", "X-Pluggy-Client-Secret": "sec"}
	status, _ = call(t, app, noItems)
	assert.Equal(t, http.StatusPreconditionRequired, status)

	bad := map[string]string{}
	for k, v := range ok {
		bad[k] = v
	}
	bad["X-Own-Card-Numbers"] = "12"
	status, msg = call(t, app, bad)
	assert.Equal(t, http.StatusBadRequest, status)
	assert.Contains(t, msg, "4 dígitos")
	assert.NotContains(t, msg, "sec", "nunca ecoar o secret")
}
