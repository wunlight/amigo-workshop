package order

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

type PaymentMethod string

const (
	PaymentCash     PaymentMethod = "CASH"
	PaymentTransfer PaymentMethod = "TRANSFER"
	PaymentQRIS     PaymentMethod = "QRIS"
)

func (p PaymentMethod) Valid() bool {
	switch p {
	case PaymentCash, PaymentTransfer, PaymentQRIS:
		return true
	}
	return false
}

type ItemType string

const (
	ItemTypeSparepart ItemType = "sparepart"
	ItemTypeOperation ItemType = "operation"
)

func (t ItemType) Valid() bool {
	return t == ItemTypeSparepart || t == ItemTypeOperation
}

type OrderRecord struct {
	ID             string
	IdempotencyKey string
	PaymentMethod  PaymentMethod
	TotalAmount    int32
	Notes          string
	Items          []OrderItemRecord
	SoldAt         time.Time
	VoidedAt       *time.Time
	VoidedBy       *string
	VoidReason     *string
	CreatedAt      time.Time
	CreatedBy      string
}

type OrderItemRecord struct {
	ID          string
	SaleID      string
	ItemType    ItemType
	SparepartID *string
	OperationID *string
	Name        string
	Qty         int16
	UnitPrice   int32
	Subtotal    int32
}

type OrderPayload struct {
	IdempotencyKey string           `json:"idempotency_key"`
	PaymentMethod  PaymentMethod    `json:"payment_method"`
	Notes          string           `json:"notes"`
	Items          []OrderItemInput `json:"items"`
}

type OrderItemInput struct {
	ItemType  ItemType `json:"item_type"`
	ItemID    string   `json:"item_id"`
	Name      string   `json:"name"`
	Qty       int16    `json:"qty"`
	UnitPrice int32    `json:"unit_price"`
}

const (
	maxIdempotencyKeyLen = 128
	maxItemsPerOrder     = 100
)

func ValidateOrder(payload OrderPayload, createdBy string) (OrderRecord, error) {
	var errs []error

	key := strings.TrimSpace(payload.IdempotencyKey)
	if key == "" || len(key) > maxIdempotencyKeyLen {
		errs = append(errs, ErrIdempotencyKeyRequired)
	}
	if !payload.PaymentMethod.Valid() {
		errs = append(errs, ErrInvalidPaymentMethod)
	}

	switch {
	case len(payload.Items) == 0:
		errs = append(errs, ErrItemRequired)
	case len(payload.Items) > maxItemsPerOrder:
		errs = append(errs, ErrTooManyItems)
	}

	items := make([]OrderItemRecord, 0, len(payload.Items))
	var total int64
	for i, raw := range payload.Items {
		item, err := ValidateOrderItem(raw)
		if err != nil {
			errs = append(errs, fmt.Errorf("items[%d]: %w", i, err))
			continue
		}
		items = append(items, item)
		total += int64(item.Subtotal)
	}
	if total > math.MaxInt32 {
		errs = append(errs, ErrAmountOverflow)
	}

	if len(errs) > 0 {
		return OrderRecord{}, errors.Join(errs...)
	}

	return OrderRecord{
		IdempotencyKey: key,
		PaymentMethod:  payload.PaymentMethod,
		TotalAmount:    int32(total),
		Notes:          strings.TrimSpace(payload.Notes),
		CreatedBy:      createdBy,
		Items:          items,
	}, nil
}

func ValidateOrderItem(in OrderItemInput) (OrderItemRecord, error) {
	var errs []error

	if !in.ItemType.Valid() {
		errs = append(errs, ErrInvalidItemType)
	}
	itemID := strings.TrimSpace(in.ItemID)
	if itemID == "" {
		errs = append(errs, ErrItemIDRequired)
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		errs = append(errs, ErrItemNameRequired)
	}
	if in.Qty <= 0 {
		errs = append(errs, ErrInvalidQty)
	}
	if in.UnitPrice < 0 {
		errs = append(errs, ErrInvalidUnitPrice)
	}
	if len(errs) > 0 {
		return OrderItemRecord{}, errors.Join(errs...)
	}

	subtotal := int64(in.Qty) * int64(in.UnitPrice)
	if subtotal > math.MaxInt32 {
		return OrderItemRecord{}, ErrAmountOverflow
	}

	item := OrderItemRecord{
		ItemType:  in.ItemType,
		Name:      name,
		Qty:       in.Qty,
		UnitPrice: in.UnitPrice,
		Subtotal:  int32(subtotal),
	}
	switch in.ItemType {
	case ItemTypeSparepart:
		item.SparepartID = &itemID
	case ItemTypeOperation:
		item.OperationID = &itemID
	}
	return item, nil
}

type OrderResponse struct {
	ID             string           `json:"id"`
	IdempotencyKey string           `json:"idempotency_key"`
	PaymentMethod  PaymentMethod    `json:"payment_method"`
	TotalAmount    int32            `json:"total_amount"`
	Notes          string           `json:"notes"`
	Items          []OrderItemResponse `json:"items"`
	SoldAt         time.Time        `json:"sold_at"`
	VoidedAt       *time.Time       `json:"voided_at,omitempty"`
	VoidedBy       *string          `json:"voided_by,omitempty"`
	VoidReason     *string          `json:"void_reason,omitempty"`
	CreatedAt      time.Time        `json:"created_at"`
	CreatedBy      string           `json:"created_by"`
}

type OrderItemResponse struct {
	ID          string     `json:"id"`
	SaleID      string     `json:"sale_id"`
	ItemType    ItemType   `json:"item_type"`
	SparepartID *string    `json:"sparepart_id,omitempty"`
	OperationID *string    `json:"operation_id,omitempty"`
	Name        string     `json:"name"`
	Qty         int16      `json:"qty"`
	UnitPrice   int32      `json:"unit_price"`
	Subtotal    int32      `json:"subtotal"`
}

type PaginationParams struct {
	Page      int
	Limit     int
	StartDate *time.Time
	EndDate   *time.Time
}

func DefaultPaginationParams() PaginationParams {
	return PaginationParams{
		Page:  1,
		Limit: 15,
	}
}

type ListResponse struct {
	Data       []OrderResponse `json:"data"`
	PrevPage   *int            `json:"prev_page,omitempty"`
	NextPage   *int            `json:"next_page,omitempty"`
	Total      int64           `json:"total"`
}

func toOrderResponse(o OrderRecord) OrderResponse {
	items := make([]OrderItemResponse, len(o.Items))
	for i, item := range o.Items {
		items[i] = OrderItemResponse{
			ID:          item.ID,
			SaleID:      item.SaleID,
			ItemType:    item.ItemType,
			SparepartID: item.SparepartID,
			OperationID: item.OperationID,
			Name:        item.Name,
			Qty:         item.Qty,
			UnitPrice:   item.UnitPrice,
			Subtotal:    item.Subtotal,
		}
	}
	return OrderResponse{
		ID:             o.ID,
		IdempotencyKey: o.IdempotencyKey,
		PaymentMethod:  o.PaymentMethod,
		TotalAmount:    o.TotalAmount,
		Notes:          o.Notes,
		Items:          items,
		SoldAt:         o.SoldAt,
		VoidedAt:       o.VoidedAt,
		VoidedBy:       o.VoidedBy,
		VoidReason:     o.VoidReason,
		CreatedAt:      o.CreatedAt,
		CreatedBy:      o.CreatedBy,
	}
}