package sale

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/wunlight/amigo/internal/sale/dashboard"
)

type Handler struct {
	sales     *SaleService
	dashboard *dashboard.Handler
	logger    *slog.Logger
}

func NewHandler(sales *SaleService, dashboard *dashboard.Handler, logger *slog.Logger) *Handler {
	return &Handler{sales: sales, dashboard: dashboard, logger: logger}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /sales", h.Checkout)
	h.dashboard.RegisterRoutes(mux)
}

type sparepartItemPayload struct {
	SparepartID string `json:"sparepart_id"`
	Name        string `json:"name"`
	Qty         int16  `json:"qty"`
	UnitPrice   int32  `json:"unit_price"`
}

type operationItemPayload struct {
	OperationID string `json:"operation_id"`
	Name        string `json:"name"`
	Qty         int16  `json:"qty"`
	UnitPrice   int32  `json:"unit_price"`
}

type checkoutRequest struct {
	IdempotencyKey string                 `json:"idempotency_key"`
	PaymentMethod  PaymentMethod          `json:"payment_method"`
	Notes          string                 `json:"notes"`
	CreatedBy      string                 `json:"created_by"` // temp
	Spareparts     []sparepartItemPayload `json:"spareparts"`
	Operations     []operationItemPayload `json:"operations"`
}

func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req checkoutRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		h.logger.Error("failed to decode checkout request",
			slog.Any("error", err),
		)
		writeError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		h.logger.Error("failed to decode checkout request",
			slog.Any("error", err),
		)
		writeError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	items := make(
		[]SaleItemInput,
		0,
		len(req.Spareparts)+len(req.Operations),
	)

	for _, item := range req.Spareparts {
		items = append(items, SaleItemInput{
			ItemType:  ItemTypeSparepart,
			ItemID:    item.SparepartID,
			Name:      item.Name,
			Qty:       item.Qty,
			UnitPrice: item.UnitPrice,
		})
	}

	for _, item := range req.Operations {
		items = append(items, SaleItemInput{
			ItemType:  ItemTypeOperation,
			ItemID:    item.OperationID,
			Name:      item.Name,
			Qty:       item.Qty,
			UnitPrice: item.UnitPrice,
		})
	}

	input := SaleInput{
		IdempotencyKey: req.IdempotencyKey,
		PaymentMethod:  req.PaymentMethod,
		Notes:          req.Notes,
		Items:          items,
	}

	createdBy := strings.TrimSpace(req.CreatedBy)
	if createdBy == "" {
		writeError(w, http.StatusBadRequest, "created_by is required")
		return
	}

	result, err := h.sales.Checkout(ctx, input, createdBy)
	if err != nil {
		h.logger.Error("failed to process checkout",
			slog.Any("error", err),
		)
		handleCheckoutError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, result)
}

func handleCheckoutError(w http.ResponseWriter, err error) {
	switch {
	// case errors.Is(err, ErrIdempotencyConflict):
	// 	writeError(w, http.StatusConflict, "idempotency key already used with different checkout data")
	// case errors.Is(err, ErrInvalidPaymentMethod),
	// 	errors.Is(err, ErrInvalidSaleItem),
	// 	errors.Is(err, ErrInvalidSaleInput):
	// 	writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "failed to process checkout")
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
