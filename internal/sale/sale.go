package sale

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

type Sale struct {
	ID             string        `json:"id"`
	IdempotencyKey string        `json:"idempotency_key"`
	PaymentMethod  PaymentMethod `json:"payment_method"`
	TotalAmount    int32         `json:"total_amount"`
	Notes          string        `json:"notes"`
	Items          []SaleItem    `json:"items"`
	SoldAt         time.Time     `json:"sold_at"`
	VoidedAt       *time.Time    `json:"voided_at"`
	VoidedBy       *string       `json:"voided_by"`
	VoidReason     *string       `json:"void_reason"`
	CreatedAt      time.Time     `json:"created_at"`
	CreatedBy      string        `json:"created_by"`
}

type SaleItem struct {
	ID          string   `json:"id"`
	SaleID      string   `json:"sale_id"`
	ItemType    ItemType `json:"item_type"`
	SparepartID *string  `json:"sparepart_id"`
	OperationID *string  `json:"operation_id"`
	Name        string   `json:"name"`
	Qty         int16    `json:"qty"`
	UnitPrice   int32    `json:"unit_price"`
	Subtotal    int32    `json:"subtotal"`
}

type SaleInput struct {
	IdempotencyKey string          `json:"idempotency_key"`
	PaymentMethod  PaymentMethod   `json:"payment_method"`
	Notes          string          `json:"notes"`
	SoldAt         *time.Time      `json:"sold_at"`
	Items          []SaleItemInput `json:"items"`
}

type SaleItemInput struct {
	ItemType  ItemType `json:"item_type"`
	ItemID    string   `json:"item_id"`
	Name      string   `json:"name"`
	Qty       int16    `json:"qty"`
	UnitPrice int32    `json:"unit_price"`
}

const (
	maxIdempotencyKeyLen = 128
	maxItemsPerSale      = 100
)

func NewSale(input SaleInput, createdBy string, now time.Time) (Sale, error) {
	var errs []error

	key := strings.TrimSpace(input.IdempotencyKey)
	if key == "" || len(key) > maxIdempotencyKeyLen {
		errs = append(errs, ErrIdempotencyKeyRequired)
	}
	if !input.PaymentMethod.Valid() {
		errs = append(errs, ErrInvalidPaymentMethod)
	}

	switch {
	case len(input.Items) == 0:
		errs = append(errs, ErrItemRequired)
	case len(input.Items) > maxItemsPerSale:
		errs = append(errs, ErrTooManyItems)
	}

	items := make([]SaleItem, 0, len(input.Items))
	var total int64
	for i, raw := range input.Items {
		item, err := NewSaleItem(raw)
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
		return Sale{}, errors.Join(errs...)
	}

	soldAt := now
	if input.SoldAt != nil && !input.SoldAt.IsZero() {
		soldAt = *input.SoldAt
	}

	return Sale{
		IdempotencyKey: key,
		PaymentMethod:  input.PaymentMethod,
		TotalAmount:    int32(total),
		Notes:          strings.TrimSpace(input.Notes),
		SoldAt:         soldAt,
		CreatedAt:      now,
		CreatedBy:      createdBy,
		Items:          items,
	}, nil
}

func NewSaleItem(in SaleItemInput) (SaleItem, error) {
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
		return SaleItem{}, errors.Join(errs...)
	}

	subtotal := int64(in.Qty) * int64(in.UnitPrice)
	if subtotal > math.MaxInt32 {
		return SaleItem{}, ErrAmountOverflow
	}

	item := SaleItem{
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
