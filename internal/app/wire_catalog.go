package app

import (
	"database/sql"
	"log/slog"

	"github.com/wunlight/amigo/internal/catalog"
)

func catalogModule(db *sql.DB, logger *slog.Logger) routeRegistrar {
	repo := catalog.NewSparepartRepo(db)
	svc := catalog.NewSparepartService(repo)
	return catalog.NewHandler(svc, logger)
}
