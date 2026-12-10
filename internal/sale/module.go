package sale

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/wunlight/amigo/internal/sale/dashboard"
	"github.com/wunlight/amigo/internal/sale/order"
)

type Module struct {
	orderHandler     *order.Handler
	dashboardHandler *dashboard.Handler
}

func NewModule(db *sql.DB, logger *slog.Logger) *Module {
	orderRepo := order.NewRepository(db)
	orderSvc := order.NewService(orderRepo)
	orderHandler := order.NewHandler(orderSvc, logger)

	dashboardRepo := dashboard.NewRepository(db)
	dashboardSvc := dashboard.NewService(dashboardRepo)
	dashboardHandler := dashboard.NewHandler(dashboardSvc, logger)

	return &Module{
		orderHandler:     orderHandler,
		dashboardHandler: dashboardHandler,
	}
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	m.orderHandler.RegisterRoutes(mux)
	m.dashboardHandler.RegisterRoutes(mux)
}