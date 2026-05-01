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
		Where("phone_number = ?", phoneNumber).
		First(&user).Error
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id int64) (*model.User,[]model.Document, error) {
	var user model.User

	err := r.db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		return nil, nil, err
	}
	var documents []model.Document
	err = r.db.WithContext(ctx).Where("user_id = ?", id).Find(&documents).Error
	if err != nil {
		return nil, nil, err
	}

	return &user, documents, nil
}

func (r *UserRepository) FindAll(ctx context.Context) ([]model.User, error) {
	var users []model.User

	err := r.db.WithContext(ctx).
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

func (r *UserRepository) UploadImage(ctx context.Context,image_url, public_id string, id int64) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	user.PassportPhotoURL = &image_url
	user.PublicID = &public_id
	err = r.db.Save(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) DeleteImage(ctx context.Context, id int64) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	user.PassportPhotoURL = nil
	user.PublicID = nil
	err = r.db.Save(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) UploadDocument(ctx context.Context, user_id int64, url, public_id, doc_type, name string) (*model.Document, error) {
	var user model.User
	err := r.db.First(&user, user_id).Error
	if err != nil {
		return nil, err
	}
	var docCount int64

	err = r.db.
		Where("user_id = ?", user_id).
		Model(&model.Document{}).
		Count(&docCount).Error
	if err != nil {
		return nil, err
	}
	if docCount >= 5 {
		return nil, errors.New("Та хамгийн ихдээ 5 баримт оруулах хийж болно")
	}
	document := &model.Document{
		UserID:   uint(user_id),
		URL:      url,
		Name:     &name,
		Type:   doc_type,
		PublicID: public_id,
	}
	err = r.db.Create(document).Error
	if err != nil {
		return nil, err
	}
	return document, nil
}

func (r *UserRepository) DeleteDocument(ctx context.Context, id int64) error {
	return r.db.Delete(&model.Document{}, id).Error
}

func (r *UserRepository) FindDocumentByID(ctx context.Context, id int64) (*model.Document, error) {
	var document model.Document
	err := r.db.WithContext(ctx).First(&document, id).Error
	if err != nil {
		return nil, err
	}
	return &document, nil
}