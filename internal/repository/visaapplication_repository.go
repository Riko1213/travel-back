package repository

import (
	"context"
	"time"

	"github.com/Riko1213/travel/internal/model"
	"gorm.io/gorm"
)

type VisaApplicationRepository struct {
	db *gorm.DB
}

func NewVisaApplicationRepository(db *gorm.DB) *VisaApplicationRepository {
	return &VisaApplicationRepository{db: db}
}

func (r *VisaApplicationRepository) Create(ctx context.Context, userID, visaID, visaGroupID int64, passport_number string, travel_date *time.Time, notes *string)(*model.VisaApplication,error){
	application := model.VisaApplication{
		UserID: uint(userID),
		VisaID: uint(visaID),
		VisaGroupID: uint(visaGroupID),
		PassportNumber: passport_number,
		TravelDate: travel_date,
		Notes: notes,
	}
	err:= r.db.Create(&application).Error
	if err!= nil{
		return nil, err
	}
	return &application, nil
}

func (r *VisaApplicationRepository) GetByID(ctx context.Context, id int64) (*model.VisaApplication, error) {
	var application model.VisaApplication
	err := r.db.WithContext(ctx).First(&application, id).Error
	if err != nil {
		return nil, err
	}
	return &application, nil
}

func (r *VisaApplicationRepository) GetList(ctx context.Context) ([]model.VisaApplication, error) {
	var applications []model.VisaApplication
	err := r.db.WithContext(ctx).Find(&applications).Error
	if err != nil {
		return nil, err
	}
	return applications, nil
}

func (r *VisaApplicationRepository) GetByUserID(ctx context.Context, userID int64) ([]model.VisaApplication, error) {
	var applications []model.VisaApplication
	err := r.db.WithContext(ctx).Preload("User").Preload("Visa").Preload("VisaGroup").Where("user_id = ?", userID).Find(&applications).Error
	if err != nil {
		return nil, err
	}
	return applications, nil
}

func (r *VisaApplicationRepository) UpdateStatus(ctx context.Context, id int64, status string) (*model.VisaApplication, error) {
	var application model.VisaApplication
	err := r.db.WithContext(ctx).Model(&application).Where("id = ?", id).Update("status", status).Error
	if err != nil {
		return nil, err
	}
	return &application, nil
}

func (r *VisaApplicationRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&model.VisaApplication{}, id).Error
}