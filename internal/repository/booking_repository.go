package repository

import (
	"context"
	"time"

	"github.com/Riko1213/travel/internal/model"
	"gorm.io/gorm"
)

type BookingRepository struct {
	db *gorm.DB
}
func NewBookingRepository(db *gorm.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(ctx context.Context, packageID, userID int64, ) (*model.Booking, error) {
	var pkg model.TravelPackage
	err := r.db.WithContext(ctx).First(&pkg, packageID).Error
	if err != nil {
		return nil, err
	}
	booking := &model.Booking{
		PackageID: uint(packageID),
		UserID: uint(userID),
		TravelDate: pkg.StartDate,
		NumTravelers: 1,
		TotalAmount: pkg.Price,

	}
	err = r.db.Create(booking).Error
	if err != nil {
		return nil, err
	}

	return booking, nil
}

func (r *BookingRepository) GetByID(ctx context.Context, id int64) (*model.Booking, error) {
	var booking model.Booking
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Package").
		Preload("VerifiedByUser").
		First(&booking, id).Error
	if err != nil {
		return nil, err
	}
	return &booking, nil
}
func (r *BookingRepository) GetByMyPackageID(ctx context.Context, packageID,userID int64) (*model.Booking, error) {
	var booking model.Booking
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Package").
		Where("package_id = ? AND user_id = ?", packageID, userID).
		First(&booking).Error
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

func (r *BookingRepository) GetByUserID(ctx context.Context, userID int64) ([]model.Booking, error) {
	var bookings []model.Booking

	err := r.db.WithContext(ctx).
		Preload("Package").
		Preload("VerifiedByUser").
		Where("user_id = ?", userID).
		Order("created_at desc").
		Find(&bookings).Error

	if err != nil {
		return nil, err
	}

	return bookings, nil
}

func (r *BookingRepository) GetList(ctx context.Context) ([]model.Booking, error) {
	var booking []model.Booking
	err := r.db.Preload("Package").Preload("User").Find(&booking).Error
	if err != nil {
		return nil, err
	}
	return booking, nil
}

func (r *BookingRepository) UpdatePayment(ctx context.Context, id int64, userID int64)(*model.Booking, error) {
	var book model.Booking
	err := r.db.First(&book, id).Error
	if err != nil {
		return nil, err
	}
	now := time.Now()
	uid := uint(userID)
	book.PaymentStatus = "paid"
	book.PaymentVerifiedAt = &now
	book.PaymentVerifiedBy = &uid
	

	err = r.db.Save(&book).Error
	if err != nil {
		return nil, err
	}
	return &book, nil
}
func (r *BookingRepository) UpdateBookingStatus(ctx context.Context, id int64, status string)(*model.Booking, error) {
	var book model.Booking
	err := r.db.First(&book, id).Error
	if err != nil {
		return nil, err
	}
	book.Status = status
	
	err = r.db.Save(&book).Error
	if err != nil {
		return nil, err
	}
	return &book, nil
}