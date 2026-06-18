package service

import (
	"order-management-system/internal/models"
	"order-management-system/internal/repository"

	"order-management-system/config"
	"order-management-system/internal/auth"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo *repository.UserRepository
	cfg      *config.Config
}

func NewAuthService(
	userRepo *repository.UserRepository,
	cfg *config.Config,
) *AuthService {

	return &AuthService{
		userRepo: userRepo,
		cfg:      cfg,
	}
}

func (s *AuthService) Register(user *models.User) error {

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(user.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}

	user.Password = string(hashedPassword)

	return s.userRepo.Create(user)
}

func (s *AuthService) Login(
	username string,
	password string,
) (string, error) {

	user, err := s.userRepo.GetByUsername(username)

	if err != nil {
		return "", err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	)

	if err != nil {
		return "", err
	}

	token, err := auth.GenerateToken(
		user.Username,
		s.cfg.JWTSecret,
	)

	if err != nil {
		return "", err
	}

	return token, nil
}
