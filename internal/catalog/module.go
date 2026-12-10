package catalog

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/wunlight/amigo/internal/catalog/operation"
	"github.com/wunlight/amigo/internal/catalog/sparepart"
)

type Module struct {
	sparepartHandler *sparepart.Handler
	operationHandler *operation.Handler
}

func NewModule(db *sql.DB, logger *slog.Logger) *Module {
	spRepo := sparepart.NewRepository(db)
	spSvc := sparepart.NewService(spRepo)
	spHandler := sparepart.NewHandler(spSvc, logger)

	opRepo := operation.NewRepository(db)
	opSvc := operation.NewService(opRepo)
	opHandler := operation.NewHandler(opSvc, logger)

	return &Module{
		sparepartHandler: spHandler,
		operationHandler: opHandler,
	}
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	m.sparepartHandler.RegisterRoutes(mux)
	m.operationHandler.RegisterRoutes(mux)
}
