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

func (s *Service) List(ctx context.Context) ([]OrderResponse, error) {
	orders, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]OrderResponse, 0, len(orders))
	for _, o := range orders {
		result = append(result, toOrderResponse(o))
	}
	return result, nil
}

func (s *Service) Void(ctx context.Context, id string, userID string, reason string) error {
	return s.repo.Void(ctx, id, userID, reason)
}