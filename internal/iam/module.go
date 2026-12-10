package iam

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/wunlight/amigo/internal/iam/auth"
	"github.com/wunlight/amigo/internal/iam/user"
)

type Module struct {
	authHandler *auth.Handler
}

func NewModule(db *sql.DB, logger *slog.Logger, jwtSecret string) *Module {
	userRepo := user.NewRepository(db)
	tokenSvc := auth.NewTokenService(jwtSecret)
	authSvc := auth.NewAuthService(userRepo)
	authHandler := auth.NewHandler(authSvc, tokenSvc, logger)

	return &Module{
		authHandler: authHandler,
	}
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	m.authHandler.RegisterRoutes(mux)
}
