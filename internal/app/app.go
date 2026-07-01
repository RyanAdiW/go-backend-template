package app

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"

	examplehttp "go-backend-template/internal/modules/example/adapter/http"
	examplepostgres "go-backend-template/internal/modules/example/adapter/postgres"
	exampleapp "go-backend-template/internal/modules/example/application"

	"go-backend-template/internal/config"
	"go-backend-template/internal/shared/database"
	"go-backend-template/internal/shared/logger"
	"go-backend-template/internal/shared/middleware"
	"go-backend-template/internal/shared/response"
	"go-backend-template/internal/shared/validator"
)

func Run() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	log := logger.New(cfg.App.Environment)

	db, err := database.NewPostgres(ctx, database.Config{
		DSN:             cfg.Database.DSN(),
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	})
	if err != nil {
		log.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	e := echo.New()
	e.HideBanner = true
	e.Validator = validator.New()
	e.Server.ReadTimeout = cfg.Server.ReadTimeout
	e.Server.WriteTimeout = cfg.Server.WriteTimeout
	e.HTTPErrorHandler = response.HTTPErrorHandler(log)
	middleware.Register(e, log)

	e.GET("/health", func(c echo.Context) error {
		checkCtx, cancel := context.WithTimeout(c.Request().Context(), 2*time.Second)
		defer cancel()

		if err := database.Ping(checkCtx, db); err != nil {
			return response.InternalError(c, "database is not reachable")
		}

		return response.Success(c, "ok", map[string]string{"status": "ok"})
	})

	exampleRepo := examplepostgres.NewRepository(db)
	exampleService := exampleapp.NewService(exampleRepo)
	exampleHandler := examplehttp.NewHandler(exampleService)
	exampleHandler.RegisterRoutes(e.Group("/api/v1"))

	serverErrors := make(chan error, 1)
	go func() {
		log.Info("starting api", "address", ":"+cfg.Server.Port, "environment", cfg.App.Environment)
		serverErrors <- e.Start(":" + cfg.Server.Port)
	}()

	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("api stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		log.Info("shutting down api")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()

		if err := e.Shutdown(shutdownCtx); err != nil {
			log.Error("shutdown api", "error", err)
			os.Exit(1)
		}
	}
}
