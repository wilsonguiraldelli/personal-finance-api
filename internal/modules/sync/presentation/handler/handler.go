// Package handler expõe o GET /sync.
package handler

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"

	"financeiro-api/internal/modules/sync/application/mapper"
	"financeiro-api/internal/modules/sync/domain/interfaces"
	"financeiro-api/internal/modules/sync/presentation/dto"
	sharedinterfaces "financeiro-api/internal/shared/domain/interfaces"
	"financeiro-api/internal/shared/presentation/handler/response"
)

const notFoundMessage = "Conta não encontrada"

type SyncHandler struct {
	useCase interfaces.ISyncUseCase
	logger  *slog.Logger
}

func NewSyncHandler(useCase interfaces.ISyncUseCase, logger *slog.Logger) *SyncHandler {
	return &SyncHandler{useCase: useCase, logger: logger}
}

func (h *SyncHandler) SetUpRoutes(router fiber.Router) {
	router.Get("/sync", h.Sync)
}

// Sync devolve tudo de ?from=AAAA-MM-DD até hoje, já resolvido.
func (h *SyncHandler) Sync(c *fiber.Ctx) error {
	var q dto.SyncQuery
	if err := c.QueryParser(&q); err != nil {
		return response.Fail(c, h.logger, fmt.Errorf("%w: %v", sharedinterfaces.ErrInvalidFrom, err), notFoundMessage)
	}
	from, err := time.Parse(time.DateOnly, q.From)
	if err != nil {
		return response.Fail(c, h.logger, fmt.Errorf("%w: use AAAA-MM-DD", sharedinterfaces.ErrInvalidFrom), notFoundMessage)
	}
	res, err := h.useCase.Sync(c.UserContext(), from)
	if err != nil {
		return response.Fail(c, h.logger, err, notFoundMessage)
	}
	return response.Success(c, fiber.StatusOK, mapper.ToSyncResponse(res))
}
