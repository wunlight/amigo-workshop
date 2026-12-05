package app

import (
	"database/sql"
	"log/slog"

	"github.com/wunlight/amigo/internal/sale"
)

func saleModule(db *sql.DB, logger *slog.Logger) routeRegistrar {
	repo := sale.NewSaleRepository(db)
	svc := sale.NewSaleService(repo)
	return sale.NewHandler(svc, logger)
}
