package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/config"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/models"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/auth/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid email or password")
)

type AuthUsecase interface {
	Register(ctx context.Context, name, email, password string) (*models.User, string, error)
	Login(ctx context.Context, email, password string) (*models.User, string, error)
	ValidateToken(tokenString string) (*jwt.MapClaims, error)
}

type authUsecase struct {
	repo repository.AuthRepository
	cfg  config.ImmutableConfig
}

func NewAuthUsecase(repo repository.AuthRepository, cfg config.ImmutableConfig) AuthUsecase {
	return &authUsecase{repo: repo, cfg: cfg}
}

func (u *authUsecase) Register(ctx context.Context, name, email, password string) (*models.User, string, error) {
	existing, _ := u.repo.GetUserByEmail(ctx, email)
	if existing != nil {
		return nil, "", ErrUserAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), u.cfg.GetBcryptCost())
	if err != nil {
		return nil, "", err
	}

	user := &models.User{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
	}

	if err := u.repo.CreateUser(ctx, user); err != nil {
		return nil, "", err
	}

	token, err := u.generateToken(user)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func (u *authUsecase) Login(ctx context.Context, email, password string) (*models.User, string, error) {
	user, err := u.repo.GetUserByEmail(ctx, email)
	if err != nil || user == nil {
		return nil, "", ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, "", ErrInvalidCredentials
	}

	token, err := u.generateToken(user)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func (u *authUsecase) generateToken(user *models.User) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user.ID.String(),
		"email":   user.Email,
		"exp":     time.Now().Add(time.Duration(u.cfg.GetJWTExpiryHrs()) * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(u.cfg.GetJWTSecret()))
}

func (u *authUsecase) ValidateToken(tokenString string) (*jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(u.cfg.GetJWTSecret()), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}

	return &claims, nil
}
