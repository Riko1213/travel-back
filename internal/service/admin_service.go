package service

import (
	"context"

	"github.com/Riko1213/travel/internal/model"
	"github.com/Riko1213/travel/internal/repository"
)

type AdminService struct {
	repo *repository.AdminRepository
}

func NewAdminService(repo *repository.AdminRepository) *AdminService {
	return &AdminService{repo: repo}
}

func (s *AdminService) GetDashboardStats(ctx context.Context) (*model.DashboardStats, error) {
	return s.repo.GetDashboardStats(ctx)
}
