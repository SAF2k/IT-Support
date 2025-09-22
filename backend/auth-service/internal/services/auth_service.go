package services

import (
	"errors"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/google/uuid" // Add this import
	"github.com/saf2k/it-exit-form/backend/auth-service/internal/models"
	"github.com/saf2k/it-exit-form/backend/auth-service/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo      *repository.UserRepo
	jwtSecret []byte
}

func NewAuthService(r *repository.UserRepo, secret string) *AuthService {
	return &AuthService{repo: r, jwtSecret: []byte(secret)}
}

func (s *AuthService) Register(u *models.User, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hash)
	u.ID = uuid.New()
	u.Status = "active"
	u.Role = "employee"
	u.CreatedAt = time.Now().UTC()
	u.UpdatedAt = time.Now().UTC()
	return s.repo.Create(u)
}

func (s *AuthService) Authenticate(email, password string) (string, error) {
	u, err := s.repo.GetByEmail(email)
	if err != nil {
		return "", err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": u.ID.String(),
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	})
	return token.SignedString(s.jwtSecret)
}
