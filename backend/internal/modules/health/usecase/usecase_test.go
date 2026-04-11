package usecase

import (
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	health_mock "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/files/mocks/health"
	"github.com/stretchr/testify/assert"
)

func TestHealthUsecase_HealthCheck(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := health_mock.NewMockRepository(ctrl)
		uc := NewHealthUsecase(mockRepo)

		mockRepo.EXPECT().HealthCheck().Return(nil)

		err := uc.HealthCheck()

		assert.NoError(t, err)
	})

	t.Run("DBDown", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := health_mock.NewMockRepository(ctrl)
		uc := NewHealthUsecase(mockRepo)

		mockRepo.EXPECT().HealthCheck().Return(errors.New("connection refused"))

		err := uc.HealthCheck()

		assert.Error(t, err)
		assert.EqualError(t, err, "connection refused")
	})
}
