package service

import (
	"context"
	"errors"

	"github.com/Riko1213/travel/internal/model"
	"github.com/Riko1213/travel/internal/repository"
)

type BookingService struct {
	repo        *repository.BookingRepository
	packageRepo *repository.PackageRepository
}

func NewBookingService(repo *repository.BookingRepository, packageRepo *repository.PackageRepository,) *BookingService {
	return &BookingService{
		repo:        repo,
		packageRepo: packageRepo,
	}
}

func (s *BookingService) Create(ctx context.Context, packageID int64, userID int64) (*model.Booking, error) {
	exists, err := s.packageRepo.ExistsByID(ctx, packageID)
	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, errors.New("аялалын багц олдсонгүй")
	}

	return s.repo.Create(ctx, packageID, userID)
}

func (s *BookingService) GetByID(ctx context.Context, id int64) (*model.Booking, error) {
	return s.repo.GetByID(ctx, id)
}
func (s *BookingService) GetByMyPackageID(ctx context.Context, packageID, userID int64) (*model.Booking, error) {
	return s.repo.GetByMyPackageID(ctx, packageID,userID)
}
func (s *BookingService) GetMyBookings(ctx context.Context, userID int64) ([]model.Booking, error) {
	return s.repo.GetByUserID(ctx, userID)
}
func (s *BookingService) GetList(ctx context.Context) ([]model.Booking, error) {
	return s.repo.GetList(ctx)
}

func (s *BookingService) UpdatePayment(ctx context.Context, id int64, userID int64) (*model.Booking, error) {
	return s.repo.UpdatePayment(ctx, id,userID)
}

func (s *BookingService) UpdateBookingStatus(ctx context.Context, id int64, status string) (*model.Booking, error) {
	return s.repo.UpdateBookingStatus(ctx, id, status)
}