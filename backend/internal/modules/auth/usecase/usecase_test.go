package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	auth_mock "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/files/mocks/auth"
	config_mock "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/files/mocks/config"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/models"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

func TestAuthUsecase_Register(t *testing.T) {
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := auth_mock.NewMockRepository(ctrl)
		mockCfg := config_mock.NewMockImmutableConfig(ctrl)
		uc := NewAuthUsecase(mockRepo, mockCfg)

		mockRepo.EXPECT().GetUserByEmail(ctx, "new@example.com").Return(nil, nil)
		mockCfg.EXPECT().GetBcryptCost().Return(10)
		mockRepo.EXPECT().CreateUser(ctx, gomock.Any()).Return(nil)
		mockCfg.EXPECT().GetJWTExpiryHrs().Return(24)
		mockCfg.EXPECT().GetJWTSecret().Return("test-secret")

		user, token, err := uc.Register(ctx, "New User", "new@example.com", "password123")

		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, "new@example.com", user.Email)
		assert.Equal(t, "New User", user.Name)
		assert.NotEmpty(t, token)
	})

	t.Run("UserAlreadyExists", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := auth_mock.NewMockRepository(ctrl)
		mockCfg := config_mock.NewMockImmutableConfig(ctrl)
		uc := NewAuthUsecase(mockRepo, mockCfg)

		existing := &models.User{Email: "exists@example.com"}
		mockRepo.EXPECT().GetUserByEmail(ctx, "exists@example.com").Return(existing, nil)

		user, token, err := uc.Register(ctx, "Dup User", "exists@example.com", "password123")

		assert.ErrorIs(t, err, ErrUserAlreadyExists)
		assert.Nil(t, user)
		assert.Empty(t, token)
	})
}

func TestAuthUsecase_Login(t *testing.T) {
	ctx := context.Background()
	password := "password123"

	t.Run("Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := auth_mock.NewMockRepository(ctrl)
		mockCfg := config_mock.NewMockImmutableConfig(ctrl)
		uc := NewAuthUsecase(mockRepo, mockCfg)

		hashed, _ := bcrypt.GenerateFromPassword([]byte(password), 10)
		user := &models.User{
			ID:       uuid.New(),
			Email:    "login@example.com",
			Password: string(hashed),
		}

		mockRepo.EXPECT().GetUserByEmail(ctx, "login@example.com").Return(user, nil)
		mockCfg.EXPECT().GetJWTExpiryHrs().Return(24)
		mockCfg.EXPECT().GetJWTSecret().Return("test-secret")

		result, token, err := uc.Login(ctx, "login@example.com", password)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "login@example.com", result.Email)
		assert.NotEmpty(t, token)
	})

	t.Run("UserNotFound", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := auth_mock.NewMockRepository(ctrl)
		mockCfg := config_mock.NewMockImmutableConfig(ctrl)
		uc := NewAuthUsecase(mockRepo, mockCfg)

		mockRepo.EXPECT().GetUserByEmail(ctx, "ghost@example.com").Return(nil, nil)

		user, token, err := uc.Login(ctx, "ghost@example.com", password)

		assert.ErrorIs(t, err, ErrInvalidCredentials)
		assert.Nil(t, user)
		assert.Empty(t, token)
	})

	t.Run("WrongPassword", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := auth_mock.NewMockRepository(ctrl)
		mockCfg := config_mock.NewMockImmutableConfig(ctrl)
		uc := NewAuthUsecase(mockRepo, mockCfg)

		hashed, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), 10)
		user := &models.User{
			ID:       uuid.New(),
			Email:    "wrong@example.com",
			Password: string(hashed),
		}

		mockRepo.EXPECT().GetUserByEmail(ctx, "wrong@example.com").Return(user, nil)

		result, token, err := uc.Login(ctx, "wrong@example.com", "wrongpassword")

		assert.ErrorIs(t, err, ErrInvalidCredentials)
		assert.Nil(t, result)
		assert.Empty(t, token)
	})
}

func TestAuthUsecase_ValidateToken(t *testing.T) {
	secret := "test-secret"

	t.Run("ValidToken", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := auth_mock.NewMockRepository(ctrl)
		mockCfg := config_mock.NewMockImmutableConfig(ctrl)
		uc := NewAuthUsecase(mockRepo, mockCfg)

		mockCfg.EXPECT().GetJWTSecret().Return(secret)

		claims := jwt.MapClaims{
			"user_id": uuid.New().String(),
			"email":   "valid@example.com",
			"exp":     time.Now().Add(1 * time.Hour).Unix(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signed, err := token.SignedString([]byte(secret))
		assert.NoError(t, err)

		result, err := uc.ValidateToken(signed)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "valid@example.com", (*result)["email"])
	})

	t.Run("ExpiredToken", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := auth_mock.NewMockRepository(ctrl)
		mockCfg := config_mock.NewMockImmutableConfig(ctrl)
		uc := NewAuthUsecase(mockRepo, mockCfg)

		mockCfg.EXPECT().GetJWTSecret().Return(secret)

		claims := jwt.MapClaims{
			"user_id": uuid.New().String(),
			"email":   "expired@example.com",
			"exp":     time.Now().Add(-1 * time.Hour).Unix(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signed, err := token.SignedString([]byte(secret))
		assert.NoError(t, err)

		result, err := uc.ValidateToken(signed)

		assert.Error(t, err)
		assert.Nil(t, result)
	})

	t.Run("InvalidSignature", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := auth_mock.NewMockRepository(ctrl)
		mockCfg := config_mock.NewMockImmutableConfig(ctrl)
		uc := NewAuthUsecase(mockRepo, mockCfg)

		mockCfg.EXPECT().GetJWTSecret().Return(secret)

		claims := jwt.MapClaims{
			"user_id": uuid.New().String(),
			"email":   "tampered@example.com",
			"exp":     time.Now().Add(1 * time.Hour).Unix(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signed, err := token.SignedString([]byte("wrong-secret"))
		assert.NoError(t, err)

		result, err := uc.ValidateToken(signed)

		assert.Error(t, err)
		assert.Nil(t, result)
	})

	t.Run("MalformedToken", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := auth_mock.NewMockRepository(ctrl)
		mockCfg := config_mock.NewMockImmutableConfig(ctrl)
		uc := NewAuthUsecase(mockRepo, mockCfg)

		mockCfg.EXPECT().GetJWTSecret().Return(secret)

		result, err := uc.ValidateToken("not-a-jwt")

		assert.Error(t, err)
		assert.Nil(t, result)
	})
}
