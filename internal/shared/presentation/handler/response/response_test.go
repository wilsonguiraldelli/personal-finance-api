package response_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"financeiro-api/internal/shared/domain/interfaces"
	"financeiro-api/internal/shared/presentation/handler/response"
	"financeiro-api/internal/shared/testutil"
)

func TestFail_PluggyCredentialErrors(t *testing.T) {
	cases := map[error]int{
		interfaces.ErrNotConfigured:                           http.StatusPreconditionRequired,
		fmt.Errorf("x: %w", interfaces.ErrInvalidCredentials): http.StatusForbidden,
		fmt.Errorf("%w: abc", interfaces.ErrUnknownItem):      http.StatusUnprocessableEntity,
		interfaces.ErrNotFound:                                http.StatusNotFound,
		fmt.Errorf("%w: x", interfaces.ErrInvalidFrom):        http.StatusBadRequest,
	}
	for err, want := range cases {
		app := fiber.New()
		app.Get("/", func(c *fiber.Ctx) error { return response.Fail(c, testutil.Discard, err, "não achei") })
		resp, e := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
		require.NoError(t, e)
		assert.Equal(t, want, resp.StatusCode, err.Error())
	}
}
