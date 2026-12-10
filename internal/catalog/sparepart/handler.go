package sparepart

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
	mux.HandleFunc("POST /spareparts", h.Create)
	mux.HandleFunc("GET /spareparts", h.List)
	mux.HandleFunc("GET /spareparts/{id}", h.GetByID)
	mux.HandleFunc("PUT /spareparts/{id}", h.Update)
	mux.HandleFunc("POST /spareparts/activate", h.Activate)
	mux.HandleFunc("POST /spareparts/deactivate", h.Deactivate)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	mux.ServeHTTP(w, r)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req SparepartPayload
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

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		json.WriteError(w, http.StatusBadRequest, "missing id")
		return
	}

	var req SparepartPayload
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