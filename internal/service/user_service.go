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

type UserService struct {
	repo *repository.UserRepository
	cld *cloudinary.Cloudinary
}

func NewUserService(repo *repository.UserRepository, cld *cloudinary.Cloudinary) *UserService {
	return &UserService{repo: repo, cld: cld}
}

func (s *UserService) GetAll(ctx context.Context) ([]model.User, error) {
	return s.repo.FindAll(ctx)
}

func (s *UserService) GetByID(ctx context.Context, id int64) (*model.User, []model.Document, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *UserService) Update(ctx context.Context, id int64, req dto.UpdateUserRequest) (*model.User, error) {
	return s.repo.Update(ctx, id, req)
}

func (s *UserService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *UserService) UploadImage(ctx context.Context, id int64, fileHeader *multipart.FileHeader) (*model.User, error) {
	if fileHeader == nil {
		return nil, errors.New("зураг олдсонгүй")
	}

	if fileHeader.Size > 5*1024*1024 {
		return nil, errors.New("зургийн хэмжээ 5MB-аас ихгүй байх ёстой")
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
		Folder:       "user-passports",
		ResourceType: "image",
	})
	if err != nil {
		return nil, err
	}

	return s.repo.UploadImage(ctx, res.SecureURL, res.PublicID, id)
}

func (s *UserService) DeleteImage(ctx context.Context, id int64) (*model.User, error) {
	user, _, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user.PassportPhotoURL == nil || user.PublicID == nil {
		return nil, errors.New("зураг олдсонгүй")
	}
	_, err = s.cld.Upload.Destroy(ctx, uploader.DestroyParams{
		PublicID: *user.PublicID,
	})
	if err != nil {
		return nil, err
	}
	return s.repo.DeleteImage(ctx, id)
}

func (s *UserService) UploadDocument(ctx context.Context, id int64, fileHeader *multipart.FileHeader) (*model.Document, error) {
	if fileHeader == nil {
		return nil, errors.New("файл олдсонгүй")
	}

	if fileHeader.Size > 10*1024*1024 {
		return nil, errors.New("файлын хэмжээ 10MB-аас ихгүй байх ёстой")
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))

	allowed := map[string]bool{
		".pdf":  true,
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".webp": true,
	}

	if !allowed[ext] {
		return nil, errors.New("зөвхөн pdf, jpg, jpeg, png, webp файл upload хийнэ")
	}
	fileType := "unknown"
	switch ext {
	case ".pdf":
		fileType = "pdf"
	case ".jpg", ".jpeg", ".png", ".webp":
		fileType = "image"
	default:
		fileType = "unknown"
	}

	file, err := fileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	resourceType := "raw"
	if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".webp" {
		resourceType = "image"
	}

	res, err := s.cld.Upload.Upload(ctx, file, uploader.UploadParams{
		Folder:       "user-documents",
		ResourceType: resourceType,
	})
	if err != nil {
		return nil, err
	}

	return s.repo.UploadDocument(ctx, id, res.SecureURL, res.PublicID, fileType, fileHeader.Filename)
}

func (s *UserService) DeleteDocument(ctx context.Context, user_id, doc_id int64) error {
	doc, err := s.repo.FindDocumentByID(ctx, doc_id)
	if err != nil {
		return  err
	}
	if doc.UserID != uint(user_id) {
		return errors.New("баримт энэ хэрэглэгчид харьяалагдахгүй")
	}
	_, err = s.cld.Upload.Destroy(ctx, uploader.DestroyParams{
		PublicID: doc.PublicID,
	})
	if err != nil {
		return err
	}
	return s.repo.DeleteDocument(ctx, doc_id)
}