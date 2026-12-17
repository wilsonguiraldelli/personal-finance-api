package response

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"

	"financeiro-api/internal/shared/domain/interfaces"
)

type successResponse struct {
	Data any `json:"data"`
	Code int `json:"code"`
}

type errorResponse struct {
	Message string `json:"message"`
	Error   string `json:"error,omitempty"`
	Code    int    `json:"code"`
}

// Success: todo JSON de sucesso sai como { data, code }.
func Success(c *fiber.Ctx, status int, data any) error {
	return c.Status(status).JSON(successResponse{Data: data, Code: status})
}

// Error: todo JSON de erro sai como { message, error, code }.
// O detalhe técnico (err) só vai na resposta para status < 500.
func Error(c *fiber.Ctx, status int, message string, err error) error {
	resp := errorResponse{Message: message, Code: status}
	if err != nil && status < fiber.StatusInternalServerError {
		resp.Error = err.Error()
	}
	return c.Status(status).JSON(resp)
}

// Fail traduz os erros do domínio em status HTTP. notFound é a mensagem do 404.
func Fail(c *fiber.Ctx, logger *slog.Logger, err error, notFound string) error {
	switch {
	case errors.Is(err, interfaces.ErrInvalidFrom):
		return Error(c, fiber.StatusBadRequest, "Data inicial inválida", err)
	case errors.Is(err, interfaces.ErrNotConfigured):
		return Error(c, fiber.StatusPreconditionRequired, "Configure a Pluggy no app", err)
	case errors.Is(err, interfaces.ErrInvalidCredentials):
		return Error(c, fiber.StatusForbidden, "A Pluggy recusou o client ID ou o secret", err)
	case errors.Is(err, interfaces.ErrUnknownItem):
		return Error(c, fiber.StatusUnprocessableEntity, err.Error(), err)
	case errors.Is(err, interfaces.ErrNotFound):
		return Error(c, fiber.StatusNotFound, notFound, err)
	case errors.Is(err, interfaces.ErrProvider):
		logger.ErrorContext(c.UserContext(), "falha no open finance", slog.String("error", err.Error()))
		return Error(c, fiber.StatusBadGateway, "Não foi possível consultar o open finance agora", err)
	default:
		logger.ErrorContext(c.UserContext(), "erro inesperado", slog.String("error", err.Error()))
		return Error(c, fiber.StatusInternalServerError, "Erro interno", err)
	}
}
