package service

import (
	"context"
	"errors"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/Riko1213/travel/internal/dto"
	"github.com/Riko1213/travel/internal/model"
	"github.com/Riko1213/travel/internal/repository"
	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)


type PackageService struct {
	repo *repository.PackageRepository
	cld *cloudinary.Cloudinary
}
func NewPackageService(repo *repository.PackageRepository, cld *cloudinary.Cloudinary) *PackageService {
	return &PackageService{repo: repo, cld: cld}
}

func (s *PackageService) Create(ctx context.Context, req *dto.CreatePackageRequest) (*model.TravelPackage, error) {
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, errors.New("start_date буруу форматтай")
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return nil, errors.New("end_date буруу форматтай")
	}
	return s.repo.Create(ctx, req.TitleMN, req.TitleEN, req.TitleJA, req.DescriptionMN, req.DescriptionEN, req.DescriptionJA, req.DurationDays, req.Price, req.Destination,startDate,endDate, req.IncludedMN, req.IncludedEN, req.IncludedJA)
}

func (s *PackageService) GetList(ctx context.Context) ([]model.TravelPackage, error) {
	return s.repo.GetList(ctx)
}

func (s *PackageService) GetListForAdmin(ctx context.Context) ([]model.TravelPackage, error) {
	return s.repo.GetListForAdmin(ctx)
}

func (s *PackageService) GetByID(ctx context.Context, id int64) (*model.TravelPackage, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *PackageService) Update(ctx context.Context, id int64, req *dto.UpdatePackageRequest) (*model.TravelPackage, error) {
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, errors.New("start_date буруу форматтай")
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return nil, errors.New("end_date буруу форматтай")
	}
	return s.repo.Update(ctx, id, req.TitleMN, req.TitleEN, req.TitleJA, req.DescriptionMN, req.DescriptionEN, req.DescriptionJA, req.DurationDays, req.Price, req.Destination,startDate,endDate, req.IncludedMN, req.IncludedEN, req.IncludedJA)
}

func (s *PackageService) UpdateActive (ctx context.Context, id int64, active bool) (*model.TravelPackage, error) {
	return s.repo.UpdateActive(ctx, id, active)
}

func (s *PackageService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *PackageService) UploadImage(ctx context.Context, id int64, fileHeader *multipart.FileHeader) (*model.TravelPackage, error) {
	if fileHeader == nil {
		return nil, errors.New("зураг файл олдсонгүй")
	}

	if fileHeader.Size > 10*1024*1024 {
		return nil, errors.New("зургийн хэмжээ 10MB-аас ихгүй байх ёстой")
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	allowed := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".webp": true,
	}

	if !allowed[ext] {
		return nil, errors.New("зөвхөн jpg, jpeg, png, webp зураг upload хийнэ")
	}

	file, err := fileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	res, err := s.cld.Upload.Upload(ctx, file, uploader.UploadParams{
		Folder:       "travel-packages",
		ResourceType: "image",
	})
	if err != nil {
		return nil, err
	}

	return s.repo.UploadImage(ctx, res.SecureURL, res.PublicID, id)
}

func (s *PackageService) DeleteImage(ctx context.Context, id int64) (*model.TravelPackage, error) {
	pkg, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if pkg.ImageURL == nil || pkg.PublicID == nil {
		return nil, errors.New("зураг олдсонгүй")
	}
	_, err = s.cld.Upload.Destroy(ctx, uploader.DestroyParams{
		PublicID: *pkg.PublicID,
	})
	if err != nil {
		return nil, err
	}

	return s.repo.DeleteImage(ctx, id)
}

func (s *PackageService) CreateHistory(ctx context.Context, id int64, req *dto.CreatePackageHistoryRequest) (*model.PackageHistory, error) {
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, errors.New("start_date буруу форматтай")
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return nil, errors.New("end_date буруу форматтай")
	}
	return s.repo.CreateHistory(ctx, uint(id), startDate, endDate, req.TouristCount)
}

func (s *PackageService) GetHistories(ctx context.Context) ([]model.PackageHistory, error) {
	return s.repo.GetHistories(ctx)
}

func (s *PackageService) UpdateHistory(ctx context.Context, id uint, req *dto.UpdatePackageHistoryRequest) (*model.PackageHistory, error) {
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, errors.New("start_date буруу форматтай")
	}
	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return nil, errors.New("end_date буруу форматтай")
	}
	return s.repo.UpdateHistory(ctx, id, startDate, endDate, req.TouristCount)
}

func (s *PackageService) DeleteHistory(ctx context.Context, id uint) error {
	return s.repo.DeleteHistory(ctx, id)
}