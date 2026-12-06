package app

import (
	"database/sql"
	"log/slog"

	"github.com/wunlight/amigo/internal/iam"
)

func iamModule(db *sql.DB, logger *slog.Logger, jwtSecret string) routeRegistrar {
	userRepo := iam.NewUserRepository(db)
	tokenSvc := iam.NewTokenService(jwtSecret)
	authSvc := iam.NewAuthService(userRepo)
	return iam.NewHandler(authSvc, tokenSvc, logger)
}
