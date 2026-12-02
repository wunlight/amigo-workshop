package app

import (
	"database/sql"
	"log/slog"

	"github.com/wunlight/amigo/internal/catalog"
)

func catalogModule(db *sql.DB, logger *slog.Logger) routeRegistrar {
	spRepo := catalog.NewSparepartRepo(db)
	spSvc := catalog.NewSparepartService(spRepo)

	opRepo := catalog.NewOperationRepo(db)
	opSvc := catalog.NewOperationService(opRepo)

	return catalog.NewHandler(spSvc, opSvc, logger)
}
