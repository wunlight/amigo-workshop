package operation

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

func (h *Handler) RegisterRoutes(mux *http.ServeMux, mw func(http.Handler) http.Handler) {
	mux.Handle("POST /operations", mw(http.HandlerFunc(h.Create)))
	mux.Handle("GET /operations", mw(http.HandlerFunc(h.List)))
	mux.Handle("GET /operations/{id}", mw(http.HandlerFunc(h.GetByID)))
	mux.Handle("PUT /operations/{id}", mw(http.HandlerFunc(h.Update)))
	mux.Handle("POST /operations/activate", mw(http.HandlerFunc(h.Activate)))
	mux.Handle("POST /operations/deactivate", mw(http.HandlerFunc(h.Deactivate)))
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req OperationPayload
	if err := json.Decode(w, r, &req); err != nil {
		json.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := h.svc.Create(r.Context(), req)
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	json.WriteResponse(w, http.StatusCreated, resp)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	resp, err := h.svc.List(r.Context(), search)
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

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		json.WriteError(w, http.StatusBadRequest, "missing id")
		return
	}

	var req OperationPayload
	if err := json.Decode(w, r, &req); err != nil {
		json.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	json.WriteResponse(w, http.StatusOK, resp)
}

func (h *Handler) Activate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		json.WriteError(w, http.StatusBadRequest, "missing id")
		return
	}

	resp, err := h.svc.Activate(r.Context(), id)
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	json.WriteResponse(w, http.StatusOK, resp)
}

func (h *Handler) Deactivate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		json.WriteError(w, http.StatusBadRequest, "missing id")
		return
	}

	resp, err := h.svc.Deactivate(r.Context(), id)
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	json.WriteResponse(w, http.StatusOK, resp)
}

func (h *Handler) handleError(w http.ResponseWriter, r *http.Request, err error) {
	switch err {
	case ErrNotFound:
		json.WriteError(w, http.StatusNotFound, err.Error())
	case ErrConflict:
		json.WriteError(w, http.StatusConflict, err.Error())
	case ErrNameRequired, ErrNameTooLong, ErrInvalidPrice:
		json.WriteError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		h.logger.Error("internal error", "err", err, "method", r.Method, "path", r.URL.Path)
		json.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
