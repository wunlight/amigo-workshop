package order

import (
	"context"
	"fmt"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Checkout(ctx context.Context, payload OrderPayload, createdBy string) (OrderResponse, error) {
	validOrder, err := ValidateOrder(payload, createdBy)
	if err != nil {
		return OrderResponse{}, err
	}

	order, err := s.repo.CreateCompleted(ctx, validOrder)
	if err != nil {
		return OrderResponse{}, fmt.Errorf("checkout order: %w", err)
	}

	return toOrderResponse(order), nil
}

func (s *Service) GetByID(ctx context.Context, id string) (OrderResponse, error) {
	order, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return OrderResponse{}, err
	}

	return toOrderResponse(order), nil
}

func (s *Service) List(ctx context.Context, params PaginationParams) (ListResponse, error) {
	orders, total, err := s.repo.List(ctx, params)
	if err != nil {
		return ListResponse{}, err
	}

	result := make([]OrderResponse, 0, len(orders))
	for _, o := range orders {
		result = append(result, toOrderResponse(o))
	}

	var prevPage, nextPage *int
	if params.Page > 1 {
		p := params.Page - 1
		prevPage = &p
	}
	if int64(params.Page*params.Limit) < total {
		p := params.Page + 1
		nextPage = &p
	}

	return ListResponse{
		Data:     result,
		PrevPage: prevPage,
		NextPage: nextPage,
		Total:    total,
	}, nil
}

func (s *Service) Void(ctx context.Context, id string, userID string, reason string) error {
	return s.repo.Void(ctx, id, userID, reason)
}