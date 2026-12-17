package api

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"financeiro-api/internal/di"
	synchandler "financeiro-api/internal/modules/sync/presentation/handler"
	"financeiro-api/internal/shared/infrastructure/resources/env"
	"financeiro-api/internal/shared/presentation/middleware"
)

func Start() {
	container := di.NewContainer()
	if err := container.InjectSingleton(context.Background()); err != nil {
		log.Fatalf("failed to inject singletons: %v", err)
	}
	container.InjectDependencies()

	app := NewApp(container)

	// Graceful shutdown: SIGINT/SIGTERM esperam as requisições em andamento.
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		_ = app.ShutdownWithTimeout(10 * time.Second)
	}()

	container.Logger.Info("api no ar", "port", container.Port, "environment", env.ENVIRONMENT)
	if err := app.Listen(fmt.Sprintf(":%d", container.Port)); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// NewApp monta o Fiber com middlewares e rotas. Separado de Start para os testes.
func NewApp(container *di.Container) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler(container.Logger),
		AppName:      "financeiro-api",
		ProxyHeader:  env.PROXY_HEADER,
	})
	app.Use(recover.New())
	app.Use(middleware.RequestLog(container.Logger))
	app.Use(cors.New(cors.Config{AllowOrigins: env.CORS_ORIGINS}))
	app.Use(middleware.RateLimitByIP(container.RateLimitIP, time.Minute))

	// Public routes
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api := app.Group("/api/v1",
		middleware.APIToken(container.APIToken),
		middleware.PluggyCredentials(),
		middleware.RateLimitByCredentials(container.RateLimitCredential, time.Minute),
	)
	registerRoutes(api, container)
	return app
}

func registerRoutes(api fiber.Router, container *di.Container) {
	synchandler.NewSyncHandler(container.SyncUseCase, container.Logger).SetUpRoutes(api)
}
