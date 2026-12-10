package catalog

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/wunlight/amigo/internal/catalog/operation"
	"github.com/wunlight/amigo/internal/catalog/sparepart"
	"github.com/wunlight/amigo/internal/iam/token"
	"github.com/wunlight/amigo/internal/platform/httpserver"
)

type Module struct {
	sparepartHandler *sparepart.Handler
	operationHandler *operation.Handler
	authMW           func(http.Handler) http.Handler
}

func NewModule(db *sql.DB, logger *slog.Logger, tokenSvc *token.Service) *Module {
	spRepo := sparepart.NewRepository(db)
	spSvc := sparepart.NewService(spRepo)
	spHandler := sparepart.NewHandler(spSvc, logger)

	opRepo := operation.NewRepository(db)
	opSvc := operation.NewService(opRepo)
	opHandler := operation.NewHandler(opSvc, logger)

	authMW := httpserver.Auth(tokenSvc, logger)

	return &Module{
		sparepartHandler: spHandler,
		operationHandler: opHandler,
		authMW:           authMW,
	}
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("/spareparts", m.authMW(http.HandlerFunc(m.sparepartHandler.ServeHTTP)))
	mux.Handle("/spareparts/", m.authMW(http.HandlerFunc(m.sparepartHandler.ServeHTTP)))
	mux.Handle("/operations", m.authMW(http.HandlerFunc(m.operationHandler.ServeHTTP)))
	mux.Handle("/operations/", m.authMW(http.HandlerFunc(m.operationHandler.ServeHTTP)))
}