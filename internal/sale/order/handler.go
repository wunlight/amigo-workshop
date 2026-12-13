package order

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/wunlight/amigo/internal/shared/json"
)

type Handler struct {
	svc    *Service
	logger *slog.Logger
}

func NewHandler(svc *Service, logger *slog.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux, mw func(http.Handler) http.Handler) {
	mux.Handle("POST /sales", mw(http.HandlerFunc(h.Checkout)))
	mux.Handle("GET /sales", mw(http.HandlerFunc(h.List)))
	mux.Handle("GET /sales/{id}", mw(http.HandlerFunc(h.GetByID)))
	mux.Handle("POST /sales/{id}/void", mw(http.HandlerFunc(h.Void)))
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
	params := DefaultPaginationParams()

	pageStr := r.URL.Query().Get("page")
	if pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			params.Page = page
		}
	}

	limitStr := r.URL.Query().Get("limit")
	if limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 && limit <= 100 {
			params.Limit = limit
		}
	}

	startDateStr := r.URL.Query().Get("start_date")
	if startDateStr != "" {
		if startDate, err := time.Parse(time.RFC3339, startDateStr); err == nil {
			params.StartDate = &startDate
		}
	}

	endDateStr := r.URL.Query().Get("end_date")
	if endDateStr != "" {
		if endDate, err := time.Parse(time.RFC3339, endDateStr); err == nil {
			params.EndDate = &endDate
		}
	}

	resp, err := h.svc.List(r.Context(), params)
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

func (h *Handler) Void(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		json.WriteError(w, http.StatusBadRequest, "missing id")
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if err := json.Decode(w, r, &req); err != nil {
		json.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	userID := r.Context().Value("user_id")
	if userID == nil {
		json.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if err := h.svc.Void(r.Context(), id, userID.(string), req.Reason); err != nil {
		h.handleError(w, r, err)
		return
	}

	json.WriteResponse(w, http.StatusOK, map[string]string{"message": "sale voided"})
}

func (h *Handler) handleError(w http.ResponseWriter, r *http.Request, err error) {
	switch err {
	case ErrOrderNotFound:
		json.WriteError(w, http.StatusNotFound, err.Error())
	case ErrIdempotencyKeyRequired, ErrInvalidPaymentMethod, ErrItemRequired, ErrTooManyItems,
		ErrInvalidItemType, ErrItemIDRequired, ErrItemNameRequired, ErrInvalidQty, ErrInvalidUnitPrice,
		ErrVoidReasonRequired:
		json.WriteError(w, http.StatusBadRequest, err.Error())
	case ErrAmountOverflow, ErrOrderVoided:
		json.WriteError(w, http.StatusBadRequest, err.Error())
	default:
		h.logger.Error("internal error", "err", err, "method", r.Method, "path", r.URL.Path)
		json.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
