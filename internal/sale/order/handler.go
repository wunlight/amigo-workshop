package order

import (
	"log/slog"
	"net/http"

	"github.com/wunlight/amigo/internal/shared/json"
)

type Handler struct {
	svc    *Service
	logger *slog.Logger
}

func NewHandler(svc *Service, logger *slog.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /sales", h.Checkout)
	mux.HandleFunc("GET /sales", h.List)
	mux.HandleFunc("GET /sales/{id}", h.GetByID)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	mux.ServeHTTP(w, r)
}

func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
	var req OrderPayload
	if err := json.Decode(w, r, &req); err != nil {
		json.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	createdBy := r.Context().Value("user_id")
	if createdBy == nil {
		json.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	resp, err := h.svc.Checkout(r.Context(), req, createdBy.(string))
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	json.WriteResponse(w, http.StatusCreated, resp)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.List(r.Context())
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	json.WriteResponse(w, http.StatusOK, resp)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		json.WriteError(w, http.StatusBadRequest, "missing id")
		return
	}

	resp, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	json.WriteResponse(w, http.StatusOK, resp)
}

func (h *Handler) handleError(w http.ResponseWriter, r *http.Request, err error) {
	switch err {
	case ErrOrderNotFound:
		json.WriteError(w, http.StatusNotFound, err.Error())
	case ErrIdempotencyKeyRequired, ErrInvalidPaymentMethod, ErrItemRequired, ErrTooManyItems,
		ErrInvalidItemType, ErrItemIDRequired, ErrItemNameRequired, ErrInvalidQty, ErrInvalidUnitPrice:
		json.WriteError(w, http.StatusBadRequest, err.Error())
	case ErrAmountOverflow:
		json.WriteError(w, http.StatusBadRequest, err.Error())
	default:
		h.logger.Error("internal error", "err", err, "method", r.Method, "path", r.URL.Path)
		json.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}