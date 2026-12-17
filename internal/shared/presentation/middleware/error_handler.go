package middleware

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"
)

// ErrorHandler recebe o que os middlewares devolvem (fiber.NewError, panics do Recover).
func ErrorHandler(logger *slog.Logger) func(c *fiber.Ctx, err error) error {
	return func(c *fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		var fe *fiber.Error
		if errors.As(err, &fe) {
			code = fe.Code
		}
		level := slog.LevelWarn
		if code >= fiber.StatusInternalServerError {
			level = slog.LevelError
		}
		logger.Log(c.UserContext(), level, "request error",
			slog.String("method", c.Method()), slog.String("path", c.Path()),
			slog.Int("status", code), slog.String("error", err.Error()))
		msg := err.Error()
		if code >= fiber.StatusInternalServerError {
			msg = "Erro interno"
		}
		return c.Status(code).JSON(fiber.Map{"message": msg, "code": code})
	}
}
