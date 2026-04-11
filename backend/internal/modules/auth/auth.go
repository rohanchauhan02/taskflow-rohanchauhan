package auth

import (
	"context"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/models"
)

//go:generate mockgen -destination=../../../files/mocks/auth/repository_mock.go -package=auth_mock github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/auth Repository
type Repository interface {
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error)
}

//go:generate mockgen -destination=../../../files/mocks/auth/usecase_mock.go -package=auth_mock github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/auth Usecase
type Usecase interface {
	Register(ctx context.Context, name, email, password string) (*models.User, string, error)
	Login(ctx context.Context, email, password string) (*models.User, string, error)
	ValidateToken(tokenString string) (*jwt.MapClaims, error)
}
