package repository

import (
	"context"

	"github.com/Riko1213/travel/internal/model"
	"gorm.io/gorm"
)

type VisaGroupRepository struct {
	db *gorm.DB
}

func NewVisaGroupRepository(db *gorm.DB) *VisaGroupRepository {
	return &VisaGroupRepository{db: db}
}

func (r *VisaGroupRepository) Create(ctx context.Context, visa_id int64, name_mn, name_en, name_ja string, docs_mn, docs_en, docs_ja []string) (*model.VisaGroup, error) {
	vgroup := &model.VisaGroup{
		VisaID: uint(visa_id),
		NameMN: name_mn,
		NameEN: name_en,
		NameJA: name_ja,
		DocsMN: docs_mn,
		DocsEN: docs_en,
		DocsJA: docs_ja,
	}
	err := r.db.Create(vgroup).Error
	if err != nil {
		return nil, err
	}
	return vgroup, nil
}

func (r *VisaGroupRepository) GetList(ctx context.Context) ([]model.VisaGroup, error) {
	var vgroup []model.VisaGroup
	err := r.db.Find(&vgroup).Error
	if err != nil {
		return nil, err
	}
	return vgroup, nil
}

func (r *VisaGroupRepository) Update(ctx context.Context, id, visa_id int64, name_mn, name_en, name_ja string, docs_mn, docs_en, docs_ja []string) (*model.VisaGroup, error) {
	var vgroup model.VisaGroup
	err := r.db.First(&vgroup, id).Error
	if err != nil {
		return nil, err
	}
	vgroup.VisaID = uint(visa_id)
	vgroup.NameMN = name_mn
	vgroup.NameEN = name_en
	vgroup.NameJA = name_ja
	vgroup.DocsMN = docs_mn
	vgroup.DocsEN = docs_en
	vgroup.DocsJA = docs_ja

	err = r.db.Save(&vgroup).Error
	if err != nil {
		return nil, err
	}
	return &vgroup, nil
}

func (r *VisaGroupRepository) ExistsByID(ctx context.Context, id int64) (bool, error) {
	var count int64

	err := r.db.WithContext(ctx).
		Model(&model.VisaGroup{}).
		Where("id = ?", id).
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *VisaGroupRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&model.VisaGroup{}, id).Error
}
