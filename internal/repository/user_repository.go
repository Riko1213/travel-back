package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Riko1213/travel/internal/dto"
	"github.com/Riko1213/travel/internal/model"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

type UserWithPassword struct {
	ID           int64     `gorm:"column:id"`
	Role 	   string    `gorm:"column:role"`
	PasswordHash string    `gorm:"column:password_hash"`
	FullName     string    `gorm:"column:full_name"`
	RegisterNumber     *string    `gorm:"column:register_number"`
	PassportPhotoURL     *string    `gorm:"column:passport_photo_url"`
	PhoneNumber  string    `gorm:"column:phone_number"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, full_name, phoneNumber, password string) (*model.User, error) {
	user := &model.User{
		FullName:     full_name,
		PhoneNumber: phoneNumber,
		PasswordHash: password,
	}

	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserRepository) FindByPhone(ctx context.Context, phoneNumber string) (*UserWithPassword, error) {
	var user UserWithPassword

	err := r.db.WithContext(ctx).
		Table("users").
		Select("id, full_name, role, register_number, phone_number, password_hash, passport_photo_url, created_at, updated_at").
		Where("phone_number = ?", phoneNumber).
		First(&user).Error
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id int64) (*model.User, error) {
	var user model.User

	err := r.db.WithContext(ctx).
		Select("id, full_name, role, register_number, phone_number, passport_photo_url, created_at, updated_at").
		First(&user, id).Error
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) FindAll(ctx context.Context) ([]model.User, error) {
	var users []model.User

	err := r.db.WithContext(ctx).
		Select("id, full_name, role, register_number, phone_number, passport_photo_url, created_at, updated_at").
		Order("id ASC").
		Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (r *UserRepository) Update(ctx context.Context, id int64, req dto.UpdateUserRequest) (*model.User, error) {
	var user model.User

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&user, id).Error; err != nil {
			return err
		}

		if req.FullName != nil {
			user.FullName = *req.FullName
		}
		if req.Register != nil {
			user.RegisterNumber = req.Register
		}
		if req.PhoneNumber != nil {
			user.PhoneNumber = *req.PhoneNumber
		}
		if req.PassportPhotoURL != nil {
			user.PassportPhotoURL = req.PassportPhotoURL
		}

		if err := tx.Save(&user).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) Delete(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Delete(&model.User{}, id)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("Хэрэглэгч олдсонгүй")
	}

	return nil
}

func (r *UserRepository) ExistsByID(ctx context.Context, id int64) (bool, error) {
	var count int64

	err := r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("id = ?", id).
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

