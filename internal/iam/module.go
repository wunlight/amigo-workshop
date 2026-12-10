package iam

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/wunlight/amigo/internal/iam/auth"
	"github.com/wunlight/amigo/internal/iam/token"
	"github.com/wunlight/amigo/internal/iam/user"
)

type Module struct {
	authHandler *auth.Handler
}

func NewModule(db *sql.DB, logger *slog.Logger, tokenSvc *token.Service) *Module {
	userRepo := user.NewRepository(db)
	authSvc := auth.NewService(userRepo)
	authHandler := auth.NewHandler(authSvc, tokenSvc, logger)

	return &Module{
		authHandler: authHandler,
	}
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	m.authHandler.RegisterRoutes(mux)
}
