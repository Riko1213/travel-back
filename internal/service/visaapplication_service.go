package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Riko1213/travel/internal/dto"
	"github.com/Riko1213/travel/internal/model"
	"github.com/Riko1213/travel/internal/repository"
)


type VisaApplicationService struct {
	repo *repository.VisaApplicationRepository
	visaRepo *repository.VisaRepository
	userRepo *repository.UserRepository
	groupRepo *repository.VisaGroupRepository
}
func NewVisaApplicationService(repo *repository.VisaApplicationRepository, visaRepo *repository.VisaRepository,userRepo *repository.UserRepository, groupRepo *repository.VisaGroupRepository) *VisaApplicationService {
	return &VisaApplicationService{
		repo: repo,
		visaRepo: visaRepo,
		userRepo: userRepo,
		groupRepo: groupRepo,
	}
}

func (s *VisaApplicationService) Create(ctx context.Context,visaID, userID, groupID int64, req *dto.CreateVisaApplicationRequest) (*model.VisaApplication, error) {
	exists, err := s.visaRepo.ExistsByID(ctx, visaID)
	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, errors.New("аялалын багц олдсонгүй")
	}
	exists, err = s.userRepo.ExistsByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, errors.New("хэрэглэгч олдсонгүй")
	}
	exists, err = s.groupRepo.ExistsByID(ctx, groupID)
	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, errors.New("аялалын багц олдсонгүй")
	}
	var travelDate *time.Time

	if req.TravelDate != nil && strings.TrimSpace(*req.TravelDate) != "" {
		parsedDate, err := time.Parse("2006-01-02", *req.TravelDate)
		if err != nil {
			return nil, errors.New("travel_date format must be yyyy-mm-dd")
		}
		travelDate = &parsedDate
	}

	return s.repo.Create(ctx, userID, visaID, groupID, req.PassportNumber, travelDate, req.Notes)
}

func (s *VisaApplicationService) GetByID(ctx context.Context, id int64) (*model.VisaApplication, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *VisaApplicationService) GetList(ctx context.Context) ([]model.VisaApplication, error) {
	return s.repo.GetList(ctx)
}

func (s *VisaApplicationService) GetByUserID(ctx context.Context, userID int64) ([]model.VisaApplication, error) {
	exists, err := s.userRepo.ExistsByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, errors.New("хэрэглэгч олдсонгүй")
	}
	return s.repo.GetByUserID(ctx, userID)
}

func (s *VisaApplicationService) UpdateStatus(ctx context.Context, id int64, status string) (*model.VisaApplication, error) {
	allowedStatuses := map[string]bool{
		"processing": true,
		"pending":  true,
		"approved": true,
		"rejected": true,
	}
	if !allowedStatuses[status] {
		return nil, errors.New("Статус нь төрөл таарахгүй байна")
	}
	return s.repo.UpdateStatus(ctx, id, status)
}

func (s *VisaApplicationService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}