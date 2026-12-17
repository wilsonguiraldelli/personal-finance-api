package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"

	"financeiro-api/internal/shared/domain/model"
)

const tooManyMessage = "Muitas requisições. Espere um pouco e tente de novo."

// RateLimitByIP limita as requisições de cada IP numa janela (antes do token: segura também
// quem tenta adivinhar o token). max <= 0 desliga.
func RateLimitByIP(max int, window time.Duration) fiber.Handler {
	return rateLimit(max, window, func(c *fiber.Ctx) string { return "ip:" + c.IP() })
}

// RateLimitByCredentials limita as requisições de cada conta da Pluggy (hash das credenciais),
// para ninguém usar a API como ponte com chaves de outra pessoa ou esgotar a cota. Vem depois
// de PluggyCredentials. max <= 0 desliga.
func RateLimitByCredentials(max int, window time.Duration) fiber.Handler {
	return rateLimit(max, window, func(c *fiber.Ctx) string { return "cred:" + model.TenantKey(c.UserContext()) })
}

func rateLimit(max int, window time.Duration, key func(*fiber.Ctx) string) fiber.Handler {
	if max <= 0 {
		return func(c *fiber.Ctx) error { return c.Next() }
	}
	return limiter.New(limiter.Config{
		Max:          max,
		Expiration:   window,
		KeyGenerator: key,
		LimitReached: func(*fiber.Ctx) error {
			return fiber.NewError(fiber.StatusTooManyRequests, tooManyMessage)
		},
	})
}
