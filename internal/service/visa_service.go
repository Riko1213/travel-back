package service

import (
	"context"

	"github.com/Riko1213/travel/internal/dto"
	"github.com/Riko1213/travel/internal/model"
	"github.com/Riko1213/travel/internal/repository"
)


type VisaService struct {
	repo *repository.VisaRepository
}
func NewVisaService(repo *repository.VisaRepository) *VisaService {
	return &VisaService{repo: repo}
}

func (s *VisaService) Create(ctx context.Context, req *dto.CreateVisaRequest) (*model.Visa, error) {
	return s.repo.Create(ctx, req.LabelMN, req.LabelEN, req.LabelJA, req.DescriptionMN, req.DescriptionEN, req.DescriptionJA, req.Duration, req.ProcessingMN, req.ProcessingEN, req.ProcessingJA)
}

func (s *VisaService) GetList(ctx context.Context) ([]model.Visa, error) {
	return s.repo.GetList(ctx)
}

func (s *VisaService) GetByID(ctx context.Context, id int64) (*model.Visa,[]model.VisaGroup, error) {
	return s.repo.GetByID(ctx,id)
}

func (s *VisaService) Update(ctx context.Context,id int64, req *dto.UpdateVisaRequest) (*model.Visa, error) {
	return s.repo.Update(ctx,id, req.LabelMN, req.LabelEN, req.LabelJA, req.DescriptionMN, req.DescriptionEN, req.DescriptionJA, req.Duration, req.ProcessingMN, req.ProcessingEN, req.ProcessingJA)
}