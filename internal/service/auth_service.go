package service

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Riko1213/travel/internal/auth"
	"github.com/Riko1213/travel/internal/config"
	"github.com/Riko1213/travel/internal/dto"
	"github.com/Riko1213/travel/internal/model"
	"github.com/Riko1213/travel/internal/repository"
)

type AuthService struct {
	repo *repository.UserRepository
	cfg  *config.Config
}

func NewAuthService(repo *repository.UserRepository, cfg *config.Config) *AuthService {
	return &AuthService{
		repo: repo,
		cfg:  cfg,
	}
}

func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequest) (*model.User, error) {
	hashed, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.Create(ctx, req.FullName, req.PhoneNumber, hashed)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, errors.New("Утасны дугаар аль хэдийн бүртгэгдсэн байна")
		}
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (string, *model.User, error) {
	u, err := s.repo.FindByPhone(ctx, req.PhoneNumber)
	if err != nil {
		return "", nil, errors.New("Утасны дугаар эсвэл нууц үг буруу байна")
	}

	if err := auth.CheckPassword(req.Password, u.PasswordHash); err != nil {
		return "", nil, errors.New("Утасны дугаар эсвэл нууц үг буруу байна")
	}

	token, err := auth.GenerateToken(u.ID, u.Role, s.cfg.JWTSecret, s.cfg.JWTIssuer, s.cfg.JWTExpiresHour)
	if err != nil {
		return "", nil, err
	}

	user := &model.User{
	ID:             u.ID,
	FullName:       u.FullName,
	PhoneNumber:    u.PhoneNumber,
	RegisterNumber: u.RegisterNumber,
	Role:           u.Role,
	PassportPhotoURL: u.PassportPhotoURL,
	CreatedAt:      u.CreatedAt,
	UpdatedAt:      u.UpdatedAt,
	}

	return token, user, nil
}