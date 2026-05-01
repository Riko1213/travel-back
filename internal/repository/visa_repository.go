package repository

import (
	"context"

	"github.com/Riko1213/travel/internal/model"
	"gorm.io/gorm"
)

type VisaRepository struct {
	db *gorm.DB
}
func NewVisaRepository(db *gorm.DB) *VisaRepository {
	return &VisaRepository{db: db}
}
func (r *VisaRepository) Create(ctx context.Context, label_mn, label_en, label_ja, description_mn, description_en, description_ja, duration, processing_mn, processing_en, processing_ja string) (*model.Visa, error) {
	visa := &model.Visa{
		LabelMN: label_mn,
		LabelEN: label_en,
		LabelJA: label_ja,
		DescriptionMN: description_mn,
		DescriptionEN: description_en,
		DescriptionJA: description_ja,
		Duration: duration,
		ProcessingMN: processing_mn,
		ProcessingEN: processing_en,
		ProcessingJA: processing_ja,
	}
	err := r.db.Create(visa).Error
	if err != nil {
		return nil, err
	}
	return visa, nil
}

func (r *VisaRepository) GetList (ctx context.Context) ([]model.Visa, error) {
	var visa []model.Visa
	err := r.db.Find(&visa).Error
	if err != nil {
		return nil, err
	}
	return visa, nil
}

func (r *VisaRepository) GetByID(ctx context.Context, id int64) (*model.Visa, []model.VisaGroup, error) {
	var visa model.Visa

	err := r.db.WithContext(ctx).First(&visa, id).Error
	if err != nil {
		return nil, nil, err
	}

	var group []model.VisaGroup

	err = r.db.WithContext(ctx).
		Where("visa_id = ?", id).
		Find(&group).Error

	if err != nil {
		return nil, nil, err
	}

	return &visa, group, nil
}

func (r *VisaRepository) Update(ctx context.Context, id int64, label_mn, label_en, label_ja, description_mn, description_en, description_ja, duration, processing_mn, processing_en, processing_ja string) (*model.Visa, error) {
	var visa model.Visa
	err := r.db.First(&visa,id).Error
	if err != nil {
		return nil, err
	}
	visa.LabelMN = label_mn
	visa.LabelEN = label_en
	visa.LabelJA = label_ja
	visa.DescriptionMN = description_mn
	visa.DescriptionEN = description_en
	visa.DescriptionJA = description_ja
	visa.Duration = duration
	visa.ProcessingMN = processing_mn
	visa.ProcessingEN = processing_en
	visa.ProcessingJA = processing_ja

	err = r.db.Save(&visa).Error
	if err != nil {
		return nil, err
	}
	return &visa, nil
}

func (r *VisaRepository) Delete(ctx context.Context, id int64) error {
	return r.db.Delete(&model.Visa{}, id).Error
}

func (r *VisaRepository) ExistsByID(ctx context.Context, id int64) (bool, error) {
	var count int64

	err := r.db.WithContext(ctx).
		Model(&model.Visa{}).
		Where("id = ?", id).
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *VisaRepository) UploadImage(ctx context.Context,image_url, public_id string, id int64) (*model.Visa, error) {
	var visa model.Visa
	err := r.db.First(&visa, id).Error
	if err != nil {
		return nil, err
	}
	visa.ImageURL = &image_url
	visa.PublicID = &public_id
	err = r.db.Save(&visa).Error
	if err != nil {
		return nil, err
	}
	return &visa, nil
}

func (r *VisaRepository) DeleteImage(ctx context.Context, id int64) (*model.Visa, error) {
	var visa model.Visa
	err := r.db.First(&visa, id).Error
	if err != nil {
		return nil, err
	}
	visa.ImageURL = nil
	visa.PublicID = nil
	err = r.db.Save(&visa).Error
	if err != nil {
		return nil, err
	}
	return &visa, nil
}