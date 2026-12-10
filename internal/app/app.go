package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/wunlight/amigo/internal/catalog"
	"github.com/wunlight/amigo/internal/iam"
	"github.com/wunlight/amigo/internal/iam/token"
	"github.com/wunlight/amigo/internal/sale"
	"github.com/wunlight/amigo/internal/platform/config"
	"github.com/wunlight/amigo/internal/platform/database"
	"github.com/wunlight/amigo/internal/platform/httpserver"
)

type App struct {
	cfg    config.Config
	logger *slog.Logger
	server *http.Server
}

func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		a.logger.Info("server starting", "port", a.cfg.Port, "env", a.cfg.Env)
		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	a.logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), a.cfg.ShutdownTimeout)
	defer cancel()

	if err := a.server.Shutdown(shutdownCtx); err != nil {
		return err
	}
	a.logger.Info("server stopped")
	return nil
}

func New(ctx context.Context, cfg config.Config, logger *slog.Logger) (*App, error) {
	db, err := database.Open(ctx, cfg.Database.DSN())
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	logger.Info("database connected",
		"host", cfg.Database.Host,
		"port", cfg.Database.Port,
		"name", cfg.Database.Name,
	)

	tokenSvc := token.NewService(cfg.JwtSecret)

	router := buildRouter(
		healthModule{},
		iam.NewModule(db, logger, tokenSvc),
		catalog.NewModule(db, logger, tokenSvc),
		sale.NewModule(db, logger, tokenSvc),
	)

	handler := httpserver.Chain(router,
		httpserver.Logging(logger),
		httpserver.Recover(logger),
	)

	return &App{
		cfg:    cfg,
		logger: logger,
		server: httpserver.New(":"+cfg.Port, handler),
	}, nil
}
