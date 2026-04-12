package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	projects_mock "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/files/mocks/projects"
	tasks_mock "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/files/mocks/tasks"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestProjectUsecase_CreateProject(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := projects_mock.NewMockRepository(ctrl)
		mockTaskRepo := tasks_mock.NewMockRepository(ctrl)
		uc := NewProjectUsecase(mockRepo, mockTaskRepo)

		mockRepo.EXPECT().Create(ctx, gomock.Any()).Return(nil)

		project, err := uc.CreateProject(ctx, userID, "My Project", "A description")

		assert.NoError(t, err)
		assert.NotNil(t, project)
		assert.Equal(t, "My Project", project.Name)
		assert.Equal(t, userID, project.OwnerID)
	})

	t.Run("RepoError", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := projects_mock.NewMockRepository(ctrl)
		mockTaskRepo := tasks_mock.NewMockRepository(ctrl)
		uc := NewProjectUsecase(mockRepo, mockTaskRepo)

		mockRepo.EXPECT().Create(ctx, gomock.Any()).Return(errors.New("db error"))

		project, err := uc.CreateProject(ctx, userID, "Fail Project", "")

		assert.Error(t, err)
		assert.Nil(t, project)
	})
}

func TestProjectUsecase_GetProject(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	projectID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := projects_mock.NewMockRepository(ctrl)
		mockTaskRepo := tasks_mock.NewMockRepository(ctrl)
		uc := NewProjectUsecase(mockRepo, mockTaskRepo)

		project := &models.Project{ID: projectID, Name: "Test", OwnerID: userID}
		taskList := []models.Task{{ID: uuid.New(), Title: "Task 1", ProjectID: projectID}}

		mockRepo.EXPECT().GetByID(ctx, projectID).Return(project, nil)
		mockTaskRepo.EXPECT().ListByProject(ctx, projectID, "", uuid.Nil, 100, 0).Return(taskList, int64(1), nil)

		result, tasks, err := uc.GetProject(ctx, userID, projectID)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "Test", result.Name)
		assert.Len(t, tasks, 1)
	})

	t.Run("ProjectNotFound", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := projects_mock.NewMockRepository(ctrl)
		mockTaskRepo := tasks_mock.NewMockRepository(ctrl)
		uc := NewProjectUsecase(mockRepo, mockTaskRepo)

		mockRepo.EXPECT().GetByID(ctx, projectID).Return(nil, nil)

		result, tasks, err := uc.GetProject(ctx, userID, projectID)

		assert.ErrorIs(t, err, ErrProjectNotFound)
		assert.Nil(t, result)
		assert.Nil(t, tasks)
	})
}

func TestProjectUsecase_ListProjects(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := projects_mock.NewMockRepository(ctrl)
		mockTaskRepo := tasks_mock.NewMockRepository(ctrl)
		uc := NewProjectUsecase(mockRepo, mockTaskRepo)

		projectList := []models.Project{
			{ID: uuid.New(), Name: "P1", OwnerID: userID},
			{ID: uuid.New(), Name: "P2", OwnerID: userID},
		}
		mockRepo.EXPECT().List(ctx, userID, 10, 0).Return(projectList, int64(2), nil)

		result, total, err := uc.ListProjects(ctx, userID, 1, 10)

		assert.NoError(t, err)
		assert.Equal(t, int64(2), total)
		assert.Len(t, result, 2)
	})
}

func TestProjectUsecase_UpdateProject(t *testing.T) {
	ctx := context.Background()
	ownerID := uuid.New()
	projectID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := projects_mock.NewMockRepository(ctrl)
		mockTaskRepo := tasks_mock.NewMockRepository(ctrl)
		uc := NewProjectUsecase(mockRepo, mockTaskRepo)

		project := &models.Project{ID: projectID, Name: "Old Name", Description: "Old", OwnerID: ownerID}
		mockRepo.EXPECT().GetByID(ctx, projectID).Return(project, nil)
		mockRepo.EXPECT().Update(ctx, gomock.Any()).Return(nil)

		result, err := uc.UpdateProject(ctx, ownerID, projectID, "New Name", "New Desc")

		assert.NoError(t, err)
		assert.Equal(t, "New Name", result.Name)
	})

	t.Run("Unauthorized", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := projects_mock.NewMockRepository(ctrl)
		mockTaskRepo := tasks_mock.NewMockRepository(ctrl)
		uc := NewProjectUsecase(mockRepo, mockTaskRepo)

		otherUser := uuid.New()
		project := &models.Project{ID: projectID, Name: "Owned", OwnerID: ownerID}
		mockRepo.EXPECT().GetByID(ctx, projectID).Return(project, nil)

		result, err := uc.UpdateProject(ctx, otherUser, projectID, "Hack", "")

		assert.ErrorIs(t, err, ErrUnauthorized)
		assert.Nil(t, result)
	})
}

func TestProjectUsecase_DeleteProject(t *testing.T) {
	ctx := context.Background()
	ownerID := uuid.New()
	projectID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := projects_mock.NewMockRepository(ctrl)
		mockTaskRepo := tasks_mock.NewMockRepository(ctrl)
		uc := NewProjectUsecase(mockRepo, mockTaskRepo)

		project := &models.Project{ID: projectID, OwnerID: ownerID}
		mockRepo.EXPECT().GetByID(ctx, projectID).Return(project, nil)
		mockRepo.EXPECT().Delete(ctx, projectID).Return(nil)

		err := uc.DeleteProject(ctx, ownerID, projectID)

		assert.NoError(t, err)
	})
}

func TestProjectUsecase_GetProjectStats(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	projectID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := projects_mock.NewMockRepository(ctrl)
		mockTaskRepo := tasks_mock.NewMockRepository(ctrl)
		uc := NewProjectUsecase(mockRepo, mockTaskRepo)

		project := &models.Project{ID: projectID, OwnerID: userID}
		byStatus := map[string]int64{"todo": 3, "done": 2}
		byAssignee := map[string]int64{"user-1": 5}

		mockRepo.EXPECT().GetByID(ctx, projectID).Return(project, nil)
		mockRepo.EXPECT().GetStats(ctx, projectID).Return(byStatus, byAssignee, nil)

		resultByStatus, resultByAssignee, err := uc.GetProjectStats(ctx, userID, projectID)

		assert.NoError(t, err)
		assert.Equal(t, int64(3), resultByStatus["todo"])
		assert.Equal(t, int64(5), resultByAssignee["user-1"])
	})
}
