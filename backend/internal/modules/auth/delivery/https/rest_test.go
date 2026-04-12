package https_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/ocuris/flux"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/files/mocks/auth"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/dto"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/models"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/auth/delivery/https"
	"github.com/stretchr/testify/assert"
)

func TestAuthHandler_Login(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUsecase := auth_mock.NewMockUsecase(ctrl)
	api := flux.New(flux.Config{Debug: true})

	https.NewHandler(api, mockUsecase)

	t.Run("Success", func(t *testing.T) {
		reqBody := dto.LoginRequest{
			Email:    "test@example.com",
			Password: "password123",
		}
		user := &models.User{
			Name:  "Test User",
			Email: "test@example.com",
		}
		token := "fake-jwt-token"

		mockUsecase.EXPECT().
			Login(gomock.Any(), reqBody.Email, reqBody.Password).
			Return(user, token, nil)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()

		api.ServeHTTP(resp, req)

		assert.Equal(t, http.StatusOK, resp.Code)

		var authResp dto.AuthResponse
		err := json.Unmarshal(resp.Body.Bytes(), &authResp)
		assert.NoError(t, err)
		assert.Equal(t, token, authResp.Token)
		assert.Equal(t, user.Email, authResp.User.Email)
	})

	t.Run("InvalidJSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString("invalid-json"))
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()

		api.ServeHTTP(resp, req)

		assert.Equal(t, http.StatusBadRequest, resp.Code)
	})
}

func TestAuthHandler_Register(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUsecase := auth_mock.NewMockUsecase(ctrl)
	api := flux.New(flux.Config{Debug: true})

	https.NewHandler(api, mockUsecase)

	t.Run("Success", func(t *testing.T) {
		reqBody := dto.RegisterRequest{
			Name:     "Test User",
			Email:    "test@example.com",
			Password: "password123",
		}
		user := &models.User{
			Name:  "Test User",
			Email: "test@example.com",
		}
		token := "fake-jwt-token"

		mockUsecase.EXPECT().
			Register(gomock.Any(), reqBody.Name, reqBody.Email, reqBody.Password).
			Return(user, token, nil)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()

		api.ServeHTTP(resp, req)

		assert.Equal(t, http.StatusCreated, resp.Code)

		var authResp dto.AuthResponse
		err := json.Unmarshal(resp.Body.Bytes(), &authResp)
		assert.NoError(t, err)
		assert.Equal(t, token, authResp.Token)
		assert.Equal(t, user.Name, authResp.User.Name)
	})
}
