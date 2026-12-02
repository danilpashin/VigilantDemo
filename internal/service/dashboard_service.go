package service

import (
	"context"

	"vigilant/internal/models"
	"vigilant/internal/repository"
)

type dashboardService struct {
	repository repository.DashboardRepository
}

func NewDashboardService(repository repository.DashboardRepository) DashboardService {
	return &dashboardService{repository: repository}
}

func (s *dashboardService) GetSummary(ctx context.Context) (*models.DashboardSummary, error) {
	return s.repository.GetDashboardSummary(ctx)
}

var _ DashboardService = (*dashboardService)(nil)
