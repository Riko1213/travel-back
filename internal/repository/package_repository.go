package repository

import (
	"context"
	"time"

	"github.com/Riko1213/travel/internal/model"
	"gorm.io/gorm"
)

type PackageRepository struct {
	db *gorm.DB
}

func NewPackageRepository(db *gorm.DB) *PackageRepository {
	return &PackageRepository{db: db}
}
func (r *PackageRepository) Create(ctx context.Context, title_mn, title_en, title_ja, description_mn, description_en, description_ja string, duration_days int, price int64, destination string, start_date, end_date time.Time, included_mn, included_en, included_ja []string) (*model.TravelPackage, error) {
	pkg := &model.TravelPackage{
		TitleMN:       title_mn,
		TitleEN:       title_en,
		TitleJA:       title_ja,
		DescriptionMN: &description_mn,
		DescriptionEN: &description_en,
		DescriptionJA: &description_ja,
		DurationDays:  duration_days,
		Price:         price,
		Destination:   destination,
		StartDate:     start_date,
		EndDate:       end_date,
		IncludedMN:    included_mn,
		IncludedEN:    included_en,
		IncludedJA:    included_ja,
	}
	err := r.db.Create(pkg).Error
	if err != nil {
		return nil, err
	}
	return pkg, nil
}

func (r *PackageRepository) GetList(ctx context.Context) ([]model.TravelPackage, error) {
	var packages []model.TravelPackage
	err := r.db.Where("is_active = ?", true).Order("created_at DESC").Find(&packages).Error
	if err != nil {
		return nil, err
	}
	return packages, nil
}
func (r *PackageRepository) GetListForAdmin(ctx context.Context) ([]model.TravelPackage, error) {
	var packages []model.TravelPackage
	err := r.db.Find(&packages).Error
	if err != nil {
		return nil, err
	}
	return packages, nil
}

func (r *PackageRepository) GetByID(ctx context.Context, id int64) (*model.TravelPackage, error) {
	var pkg model.TravelPackage
	err := r.db.First(&pkg, id).Error
	if err != nil {
		return nil, err
	}
	return &pkg, nil
}

func (r *PackageRepository) Update(ctx context.Context, id int64, title_mn, title_en, title_ja, description_mn, description_en, description_ja string, duration_days int, price int64, destination string, start_date, end_date time.Time, included_mn, included_en, included_ja []string) (*model.TravelPackage, error) {
	var pkg model.TravelPackage
	err := r.db.First(&pkg, id).Error
	if err != nil {
		return nil, err
	}
	pkg.TitleMN = title_mn
	pkg.TitleEN = title_en
	pkg.TitleJA = title_ja
	pkg.DescriptionMN = &description_mn
	pkg.DescriptionEN = &description_en
	pkg.DescriptionJA = &description_ja
	pkg.DurationDays = duration_days
	pkg.Price = price
	pkg.Destination = destination
	pkg.StartDate = start_date
	pkg.EndDate = end_date
	pkg.IncludedMN = included_mn
	pkg.IncludedEN = included_en
	pkg.IncludedJA = included_ja
	err = r.db.Save(&pkg).Error
	if err != nil {
		return nil, err
	}
	return &pkg, nil
}
func (r *PackageRepository) ExistsByID(ctx context.Context, id int64) (bool, error) {
	var count int64

	err := r.db.WithContext(ctx).
		Model(&model.TravelPackage{}).
		Where("id = ?", id).
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *PackageRepository) UpdateActive(ctx context.Context, id int64, is_active bool) (*model.TravelPackage, error) {
	var pkg model.TravelPackage
	err := r.db.First(&pkg, id).Error
	if err != nil {
		return nil, err
	}
	pkg.IsActive = is_active
	err = r.db.Save(&pkg).Error
	if err != nil {
		return nil, err
	}
	return &pkg, nil
}

func (r *PackageRepository) Delete(ctx context.Context, id int64) error {
	return r.db.Delete(&model.TravelPackage{}, id).Error
}

func (r *PackageRepository) UploadImage(ctx context.Context, image_url, public_id string, id int64) (*model.TravelPackage, error) {
	var pkg model.TravelPackage
	err := r.db.First(&pkg, id).Error
	if err != nil {
		return nil, err
	}
	pkg.ImageURL = &image_url
	pkg.PublicID = &public_id
	err = r.db.Save(&pkg).Error
	if err != nil {
		return nil, err
	}
	return &pkg, nil
}
func (r *PackageRepository) DeleteImage(ctx context.Context, id int64) (*model.TravelPackage, error) {
	var pkg model.TravelPackage
	err := r.db.First(&pkg, id).Error
	if err != nil {
		return nil, err
	}
	pkg.ImageURL = nil
	pkg.PublicID = nil
	err = r.db.Save(&pkg).Error
	if err != nil {
		return nil, err
	}
	return &pkg, nil
}

func (r *PackageRepository) CreateHistory(ctx context.Context, packageID uint, startDate, endDate time.Time, touristCount int) (*model.PackageHistory, error) {
	history := &model.PackageHistory{
		PackageID:    packageID,
		StartDate:    startDate,
		EndDate:      endDate,
		TouristCount: touristCount,
	}
	err := r.db.Create(history).Error
	if err != nil {
		return nil, err
	}
	return history, nil
}

func (r *PackageRepository) GetHistories(ctx context.Context) ([]model.PackageHistory, error) {
	var histories []model.PackageHistory
	err := r.db.Preload("Package").Find(&histories).Error
	if err != nil {
		return nil, err
	}
	return histories, nil
}

func (r *PackageRepository) UpdateHistory(ctx context.Context, id uint, startDate, endDate time.Time, touristCount int) (*model.PackageHistory, error) {
	var history model.PackageHistory
	err := r.db.First(&history, id).Error
	if err != nil {
		return nil, err
	}
	history.StartDate = startDate
	history.EndDate = endDate
	history.TouristCount = touristCount
	err = r.db.Save(&history).Error
	if err != nil {
		return nil, err
	}
	return &history, nil
}

func (r *PackageRepository) DeleteHistory(ctx context.Context, id uint) error {
	return r.db.Delete(&model.PackageHistory{}, id).Error
}
