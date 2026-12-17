package di

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	cardsmodel "financeiro-api/internal/modules/cards/domain/model"
	syncusecase "financeiro-api/internal/modules/sync/application/usecase"
	syncinterfaces "financeiro-api/internal/modules/sync/domain/interfaces"
	"financeiro-api/internal/shared/application"
	"financeiro-api/internal/shared/infrastructure/resources/env"
	"financeiro-api/internal/shared/infrastructure/service"
	"financeiro-api/internal/shared/infrastructure/service/request"
	"financeiro-api/pkg/logger"
)

type Container struct {
	Logger   *slog.Logger
	Port     int
	APIToken string
	// Requisições por minuto, por IP e por conta da Pluggy (0 desliga).
	RateLimitIP         int
	RateLimitCredential int

	PluggyHTTP request.HTTPClient

	SyncUseCase syncinterfaces.ISyncUseCase
}

func NewContainer() *Container {
	return &Container{}
}

// InjectSingleton é a fase 1: tudo o que pode falhar, com o erro embrulhado em %w.
func (c *Container) InjectSingleton(ctx context.Context) error {
	c.Logger = logger.New(env.LOG_LEVEL, nil)

	port, err := strconv.Atoi(env.PORT)
	if err != nil {
		return fmt.Errorf("PORT inválida: %w", err)
	}
	c.Port = port

	c.APIToken = env.APP_API_TOKEN
	if c.APIToken == "" && env.ENVIRONMENT != "dev" {
		return fmt.Errorf("APP_API_TOKEN é obrigatório quando ENVIRONMENT=%s", env.ENVIRONMENT)
	}
	if c.APIToken == "" {
		c.Logger.WarnContext(ctx, "APP_API_TOKEN vazio: a API está aberta (aceito só em dev)")
	}

	if c.RateLimitIP, err = strconv.Atoi(env.RATE_LIMIT_IP); err != nil || c.RateLimitIP < 0 {
		return fmt.Errorf("RATE_LIMIT_IP inválido: %q", env.RATE_LIMIT_IP)
	}
	if c.RateLimitCredential, err = strconv.Atoi(env.RATE_LIMIT_CREDENTIAL); err != nil || c.RateLimitCredential < 0 {
		return fmt.Errorf("RATE_LIMIT_CREDENTIAL inválido: %q", env.RATE_LIMIT_CREDENTIAL)
	}

	// As credenciais da Pluggy (client ID, secret, Item IDs e finais dos cartões) chegam do app
	// em cada requisição; o backend não as guarda.

	base := request.NewClient(
		request.WithBaseURL(env.PLUGGY_BASE_URL),
		request.WithTimeout(20*time.Second),
	)
	c.PluggyHTTP = service.NewPluggyAuthClient(base, "", "", c.Logger)
	return nil
}

// InjectDependencies é a fase 2: só liga construtores com o que a fase 1 deixou pronto.
func (c *Container) InjectDependencies() {
	pluggy := service.NewPluggyService(c.PluggyHTTP, c.Logger)
	catalog := application.NewCatalog(pluggy, nil, c.Logger)
	c.SyncUseCase = syncusecase.NewSyncUseCase(catalog, cardsmodel.NewOwnCards(nil))
}
