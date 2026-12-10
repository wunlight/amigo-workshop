package dashboard

import (
	"log/slog"
	"net/http"

	"github.com/wunlight/amigo/internal/shared/json"
)

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /dashboard", h.GetDashboard)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	mux.ServeHTTP(w, r)
}

func (h *Handler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	result, err := h.service.GetDashboard(ctx)
	if err != nil {
		h.logger.Error("failed to get dashboard",
			slog.Any("error", err),
		)

		json.WriteError(w, http.StatusInternalServerError, "failed to get dashboard")
		return
	}

	json.WriteResponse(w, http.StatusOK, result)
}