package app

import (
	"database/sql"
	"log/slog"

	"github.com/wunlight/amigo/internal/sale"
	"github.com/wunlight/amigo/internal/sale/dashboard"
)

func saleModule(db *sql.DB, logger *slog.Logger) routeRegistrar {
	repo := sale.NewSaleRepository(db)
	svc := sale.NewSaleService(repo)

	dashboardRepo := dashboard.NewRepository(db)
	dashboardSvc := dashboard.NewService(&dashboardRepo)
	dashboardHandler := dashboard.NewHandler(&dashboardSvc, logger)

	return sale.NewHandler(svc, dashboardHandler, logger)
}
