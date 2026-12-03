package sale

import (
	"context"
	"fmt"
)

type SaleService struct {
	repo SaleRepository
}

func NewSaleService(repo SaleRepository) *SaleService {
	return &SaleService{repo: repo}
}

func (s *SaleService) Checkout(ctx context.Context, input SaleInput, createdBy string) (Sale, error) {
	sale, err := NewSale(input, createdBy)
	if err != nil {
		return Sale{}, err
	}

	result, err := s.repo.CreateCompleted(ctx, sale)
	if err != nil {
		return Sale{}, fmt.Errorf("checkout sale: %w", err)
	}

	return result, nil
}
