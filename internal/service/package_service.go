package service

import (
	"context"
	"errors"
	"time"

	"github.com/Riko1213/travel/internal/dto"
	"github.com/Riko1213/travel/internal/model"
	"github.com/Riko1213/travel/internal/repository"
)


type PackageService struct {
	repo *repository.PackageRepository
}
func NewPackageService(repo *repository.PackageRepository) *PackageService {
	return &PackageService{repo: repo}
}

func (s *PackageService) Create(ctx context.Context, req *dto.CreatePackageRequest) (*model.TravelPackage, error) {
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, errors.New("start_date буруу форматтай")
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return nil, errors.New("end_date буруу форматтай")
	}
	return s.repo.Create(ctx, req.TitleMN, req.TitleEN, req.TitleJA, req.DescriptionMN, req.DescriptionEN, req.DescriptionJA, req.DurationDays, req.Price, req.Destination,startDate,endDate, req.IncludedMN, req.IncludedEN, req.IncludedJA)
}

func (s *PackageService) GetList(ctx context.Context) ([]model.TravelPackage, error) {
	return s.repo.GetList(ctx)
}

func (s *PackageService) GetByID(ctx context.Context, id int64) (*model.TravelPackage, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *PackageService) Update(ctx context.Context, id int64, req *dto.UpdatePackageRequest) (*model.TravelPackage, error) {
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, errors.New("start_date буруу форматтай")
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return nil, errors.New("end_date буруу форматтай")
	}
	return s.repo.Update(ctx, id, req.TitleMN, req.TitleEN, req.TitleJA, req.DescriptionMN, req.DescriptionEN, req.DescriptionJA, req.DurationDays, req.Price, req.Destination,startDate,endDate, req.IncludedMN, req.IncludedEN, req.IncludedJA)
}