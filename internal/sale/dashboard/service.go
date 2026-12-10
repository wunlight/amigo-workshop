package dashboard

import (
	"context"
	"time"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetDashboard(ctx context.Context) (DashboardResponse, error) {
	var result DashboardResponse

	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return result, err
	}

	now := time.Now().In(loc)
	today := time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		0, 0, 0, 0,
		loc,
	)
	tomorrow := today.AddDate(0, 0, 1)

	summary, err := s.repo.GetSalesSummary(
		ctx,
		today,
		tomorrow,
	)
	if err != nil {
		return result, err
	}
	result.Summary = summary

	overviewStart := today.AddDate(
		0, 0, -(7 - 1),
	)
	overview, err := s.repo.GetSalesOverview(
		ctx,
		overviewStart,
		tomorrow,
		ChartIntervalDay,
	)
	if err != nil {
		return result, err
	}
	result.SalesOverview = overview

	paymentMethods, err := s.repo.GetPaymentMethods(
		ctx,
		today,
		tomorrow,
	)
	if err != nil {
		return result, err
	}
	result.PaymentMethods = paymentMethods

	recentTransactions, err := s.repo.GetRecentTransactions(
		ctx,
		today,
		tomorrow,
		10,
	)
	if err != nil {
		return result, err
	}
	result.RecentTransactions = recentTransactions

	topOperations, err := s.repo.GetTopOperations(
		ctx,
		today,
		tomorrow,
		5,
	)
	if err != nil {
		return result, err
	}
	result.TopOperations = topOperations

	topSpareparts, err := s.repo.GetTopSpareparts(
		ctx,
		today,
		tomorrow,
		5,
	)
	if err != nil {
		return result, err
	}

	result.TopSpareparts = topSpareparts

	return result, nil
}
