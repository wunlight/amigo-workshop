package sale

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/wunlight/amigo/internal/sale/dashboard"
	"github.com/wunlight/amigo/internal/sale/order"
	"github.com/wunlight/amigo/internal/iam/token"
	"github.com/wunlight/amigo/internal/platform/httpserver"
)

type Module struct {
	orderHandler     *order.Handler
	dashboardHandler *dashboard.Handler
	authMW           func(http.Handler) http.Handler
}

func NewModule(db *sql.DB, logger *slog.Logger, tokenSvc *token.Service) *Module {
	orderRepo := order.NewRepository(db)
	orderSvc := order.NewService(orderRepo)
	orderHandler := order.NewHandler(orderSvc, logger)

	dashboardRepo := dashboard.NewRepository(db)
	dashboardSvc := dashboard.NewService(dashboardRepo)
	dashboardHandler := dashboard.NewHandler(dashboardSvc, logger)

	authMW := httpserver.Auth(tokenSvc, logger)

	return &Module{
		orderHandler:     orderHandler,
		dashboardHandler: dashboardHandler,
		authMW:           authMW,
	}
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("/sales", m.authMW(http.HandlerFunc(m.orderHandler.ServeHTTP)))
	mux.Handle("/sales/", m.authMW(http.HandlerFunc(m.orderHandler.ServeHTTP)))
	mux.Handle("/dashboard", m.authMW(http.HandlerFunc(m.dashboardHandler.ServeHTTP)))
}