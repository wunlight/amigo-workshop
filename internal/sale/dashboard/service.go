package dashboard

import (
	"context"
	"time"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return Service{repo: repo}
}

func (s *Service) GetDashboard(ctx context.Context) (SalesSummary, error) {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return SalesSummary{}, err
	}

	now := time.Now().In(loc)

	start := time.Date(
		now.Year(), now.Month(), now.Day(),
		0, 0, 0, 0, loc,
	)

	end := start.AddDate(0, 0, 1)

	return s.repo.GetSalesSummary(ctx, start, end)
}
