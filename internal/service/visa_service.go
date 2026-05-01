package service

import (
	"context"
	"errors"
	"mime/multipart"
	"path/filepath"
	"strings"

	"github.com/Riko1213/travel/internal/dto"
	"github.com/Riko1213/travel/internal/model"
	"github.com/Riko1213/travel/internal/repository"
	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)


type VisaService struct {
	repo *repository.VisaRepository
	cld *cloudinary.Cloudinary
}
func NewVisaService(repo *repository.VisaRepository, cld *cloudinary.Cloudinary) *VisaService {
	return &VisaService{repo: repo, cld: cld}
}

func (s *VisaService) Create(ctx context.Context, req *dto.CreateVisaRequest) (*model.Visa, error) {
	return s.repo.Create(ctx, req.LabelMN, req.LabelEN, req.LabelJA, req.DescriptionMN, req.DescriptionEN, req.DescriptionJA, req.Duration, req.ProcessingMN, req.ProcessingEN, req.ProcessingJA)
}

func (s *VisaService) GetList(ctx context.Context) ([]model.Visa, error) {
	return s.repo.GetList(ctx)
}

func (s *VisaService) GetByID(ctx context.Context, id int64) (*model.Visa,[]model.VisaGroup, error) {
	return s.repo.GetByID(ctx,id)
}

func (s *VisaService) Update(ctx context.Context,id int64, req *dto.UpdateVisaRequest) (*model.Visa, error) {
	return s.repo.Update(ctx,id, req.LabelMN, req.LabelEN, req.LabelJA, req.DescriptionMN, req.DescriptionEN, req.DescriptionJA, req.Duration, req.ProcessingMN, req.ProcessingEN, req.ProcessingJA)
}

func (s *VisaService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *VisaService) UploadImage(ctx context.Context, id int64, fileHeader *multipart.FileHeader) (*model.Visa, error) {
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
		Folder:       "travel-visa-packages",
		ResourceType: "image",
	})
	if err != nil {
		return nil, err
	}

	return s.repo.UploadImage(ctx, res.SecureURL, res.PublicID, id)
}

func (s *VisaService) DeleteImage(ctx context.Context, id int64) (*model.Visa, error) {
	visa,group, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if len(group) < 0 {
		return nil, errors.New("энэ визэнд холбогдсон бүлгүүд байгаа тул зургийг устгах боломжгүй")
	}
	if visa.ImageURL == nil || visa.PublicID == nil {
		return nil, errors.New("зураг олдсонгүй")
	}
	_, err = s.cld.Upload.Destroy(ctx, uploader.DestroyParams{
		PublicID: *visa.PublicID,
	})
	if err != nil {
		return nil, err
	}
	return s.repo.DeleteImage(ctx, id)
}