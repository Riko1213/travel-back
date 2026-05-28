package service

import (
	"context"
	"errors"

	"github.com/Riko1213/travel/internal/dto"
	"github.com/Riko1213/travel/internal/model"
	"github.com/Riko1213/travel/internal/repository"
)

type VisaGroupService struct {
	repo     *repository.VisaGroupRepository
	visaRepo *repository.VisaRepository
}

func NewVisaGroupService(repo *repository.VisaGroupRepository, visaRepo *repository.VisaRepository) *VisaGroupService {
	return &VisaGroupService{
		repo:     repo,
		visaRepo: visaRepo,
	}
}

func (s *VisaGroupService) Create(ctx context.Context, visaID int64, req *dto.CreateVisaGroupRequest) (*model.VisaGroup, error) {
	exists, err := s.visaRepo.ExistsByID(ctx, visaID)
	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, errors.New("аялалын багц олдсонгүй")
	}

	return s.repo.Create(ctx, visaID, req.NameMN, req.NameEN, req.NameJA, req.DocsMN, req.DocsEN, req.DocsJA)
}

func (s *VisaGroupService) GetList(ctx context.Context) ([]model.VisaGroup, error) {
	return s.repo.GetList(ctx)
}

func (s *VisaGroupService) Update(ctx context.Context, id int64, req *dto.UpdateVisaGroupRequest) (*model.VisaGroup, error) {
	exists, err := s.visaRepo.ExistsByID(ctx, req.VisaID)
	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, errors.New("аялалын багц олдсонгүй")
	}
	return s.repo.Update(ctx, id, req.VisaID, req.NameMN, req.NameEN, req.NameJA, req.DocsMN, req.DocsEN, req.DocsJA)
}

func (s *VisaGroupService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
