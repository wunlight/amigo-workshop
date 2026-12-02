package catalog

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
)

type Handler struct {
	spareparts *SparepartService
	operations *OperationService
	logger     *slog.Logger
}

func NewHandler(spareparts *SparepartService, operations *OperationService, logger *slog.Logger) *Handler {
	return &Handler{spareparts: spareparts, operations: operations, logger: logger}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /spareparts", h.createSparepart)
	mux.HandleFunc("GET /spareparts", h.listSparepart)
	mux.HandleFunc("GET /spareparts/{id}", h.getSparepart)
	mux.HandleFunc("PUT /spareparts/{id}", h.updateSparepart)

	mux.HandleFunc("POST /operations", h.createOperation)
	mux.HandleFunc("GET /operations", h.listOperation)
	mux.HandleFunc("GET /operations/{id}", h.getOperation)
	mux.HandleFunc("PUT /operations/{id}", h.updateOperation)
}

type sparepartRequest struct {
	Name         string `json:"name"`
	DefaultPrice int32  `json:"default_price"`
}

func (h *Handler) createSparepart(w http.ResponseWriter, r *http.Request) {
	var req sparepartRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	sp, err := h.spareparts.Create(r.Context(), SparepartInput{
		Name:         req.Name,
		DefaultPrice: req.DefaultPrice,
	})
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, sp)
}

func (h *Handler) listSparepart(w http.ResponseWriter, r *http.Request) {
	sp, err := h.spareparts.List(r.Context())
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, sp)
}

func (h *Handler) getSparepart(w http.ResponseWriter, r *http.Request) {
	sp, err := h.spareparts.GetByID(r.Context(), r.PathValue("id"))
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, sp)
}

func (h *Handler) updateSparepart(w http.ResponseWriter, r *http.Request) {
	var req sparepartRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	sp, err := h.spareparts.Update(r.Context(), r.PathValue("id"), SparepartInput{
		Name:         req.Name,
		DefaultPrice: req.DefaultPrice,
	})
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, sp)
}

type operationRequest struct {
	Name         string `json:"name"`
	DefaultPrice int32  `json:"default_price"`
}

func (h *Handler) createOperation(w http.ResponseWriter, r *http.Request) {
	var req operationRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	sp, err := h.operations.Create(r.Context(), OperationInput{
		Name:         req.Name,
		DefaultPrice: req.DefaultPrice,
	})
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, sp)
}

func (h *Handler) listOperation(w http.ResponseWriter, r *http.Request) {
	sp, err := h.operations.List(r.Context())
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, sp)
}

func (h *Handler) getOperation(w http.ResponseWriter, r *http.Request) {
	sp, err := h.operations.GetByID(r.Context(), r.PathValue("id"))
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, sp)
}

func (h *Handler) updateOperation(w http.ResponseWriter, r *http.Request) {
	var req operationRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	sp, err := h.operations.Update(r.Context(), r.PathValue("id"), OperationInput{
		Name:         req.Name,
		DefaultPrice: req.DefaultPrice,
	})
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, sp)
}

func (h *Handler) handleError(w http.ResponseWriter, r *http.Request, err error) {
	var ve *ValidationError

	switch {
	case errors.As(err, &ve):
		writeError(w, http.StatusUnprocessableEntity, ve.Message)
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, "entity not found")
	case errors.Is(err, ErrConflict):
		writeError(w, http.StatusConflict, "entity with this name already exists")
	default:
		h.logger.Error("internal error", "err", err, "method", r.Method, "path", r.URL.Path)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("body must contain a single JSON object")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
