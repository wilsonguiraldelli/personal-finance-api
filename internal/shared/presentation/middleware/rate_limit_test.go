package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"financeiro-api/internal/shared/presentation/middleware"
	"financeiro-api/internal/shared/testutil"
)

func status(t *testing.T, app *fiber.App, headers map[string]string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := app.Test(req)
	require.NoError(t, err)
	return resp.StatusCode
}

func ok(c *fiber.Ctx) error { return c.SendStatus(http.StatusNoContent) }

func TestRateLimitByIP(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler(testutil.Discard)})
	app.Use(middleware.RateLimitByIP(2, time.Minute))
	app.Get("/x", ok)

	assert.Equal(t, http.StatusNoContent, status(t, app, nil))
	assert.Equal(t, http.StatusNoContent, status(t, app, nil))
	assert.Equal(t, http.StatusTooManyRequests, status(t, app, nil))
}

func TestRateLimitByCredentials_SeparatesPeople(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler(testutil.Discard)})
	app.Use(middleware.PluggyCredentials(), middleware.RateLimitByCredentials(1, time.Minute))
	app.Get("/x", ok)
	ana := map[string]string{
		middleware.HeaderPluggyClientID: "ana", middleware.HeaderPluggyClientSecret: "s", middleware.HeaderPluggyItemIDs: "i",
	}
	bia := map[string]string{
		middleware.HeaderPluggyClientID: "bia", middleware.HeaderPluggyClientSecret: "s", middleware.HeaderPluggyItemIDs: "i",
	}

	assert.Equal(t, http.StatusNoContent, status(t, app, ana))
	assert.Equal(t, http.StatusTooManyRequests, status(t, app, ana))
	assert.Equal(t, http.StatusNoContent, status(t, app, bia), "outra pessoa tem a própria cota")
}

func TestRateLimit_ZeroDisables(t *testing.T) {
	app := fiber.New()
	app.Use(middleware.RateLimitByIP(0, time.Minute))
	app.Get("/x", ok)
	for range 5 {
		assert.Equal(t, http.StatusNoContent, status(t, app, nil))
	}
}
