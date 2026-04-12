package usecase

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	projects_mock "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/files/mocks/projects"
	tasks_mock "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/files/mocks/tasks"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/constants"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestTaskUsecase_CreateTask(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	projectID := uuid.New()

	t.Run("Success_WithDefaults", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockTaskRepo := tasks_mock.NewMockRepository(ctrl)
		mockProjectRepo := projects_mock.NewMockRepository(ctrl)
		uc := NewTaskUsecase(mockTaskRepo, mockProjectRepo)

		project := &models.Project{ID: projectID, OwnerID: userID}
		mockProjectRepo.EXPECT().GetByID(ctx, projectID).Return(project, nil)
		mockTaskRepo.EXPECT().Create(ctx, gomock.Any()).Return(nil)

		task := &models.Task{
			Title:     "New Task",
			ProjectID: projectID,
		}

		result, err := uc.CreateTask(ctx, userID, task)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "New Task", result.Title)
		assert.Equal(t, userID, result.CreatorID)
		assert.Equal(t, constants.TaskStatusTodo, result.Status)
	})

	t.Run("ProjectNotFound", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockTaskRepo := tasks_mock.NewMockRepository(ctrl)
		mockProjectRepo := projects_mock.NewMockRepository(ctrl)
		uc := NewTaskUsecase(mockTaskRepo, mockProjectRepo)

		mockProjectRepo.EXPECT().GetByID(ctx, projectID).Return(nil, nil)

		task := &models.Task{Title: "Orphan", ProjectID: projectID}

		result, err := uc.CreateTask(ctx, userID, task)

		assert.Error(t, err)
		assert.EqualError(t, err, "project not found")
		assert.Nil(t, result)
	})
}

func TestTaskUsecase_ListTasks(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()

	t.Run("Success_NoFilter", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockTaskRepo := tasks_mock.NewMockRepository(ctrl)
		mockProjectRepo := projects_mock.NewMockRepository(ctrl)
		uc := NewTaskUsecase(mockTaskRepo, mockProjectRepo)

		taskList := []models.Task{
			{ID: uuid.New(), Title: "T1", ProjectID: projectID, Status: constants.TaskStatusTodo},
			{ID: uuid.New(), Title: "T2", ProjectID: projectID, Status: constants.TaskStatusDone},
		}
		mockTaskRepo.EXPECT().ListByProject(ctx, projectID, "", uuid.Nil, 10, 0).Return(taskList, int64(2), nil)

		result, total, err := uc.ListTasks(ctx, projectID, "", uuid.Nil, 1, 10)

		assert.NoError(t, err)
		assert.Equal(t, int64(2), total)
		assert.Len(t, result, 2)
	})
}

func TestTaskUsecase_UpdateTask(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	taskID := uuid.New()
	projectID := uuid.New()

	t.Run("Success_PartialUpdate", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockTaskRepo := tasks_mock.NewMockRepository(ctrl)
		mockProjectRepo := projects_mock.NewMockRepository(ctrl)
		uc := NewTaskUsecase(mockTaskRepo, mockProjectRepo)

		existing := &models.Task{
			ID:          taskID,
			Title:       "Original",
			Description: "Old desc",
			Status:      constants.TaskStatusTodo,
			Priority:    constants.TaskPriorityLow,
			ProjectID:   projectID,
			CreatorID:   userID,
		}
		mockTaskRepo.EXPECT().GetByID(ctx, taskID).Return(existing, nil)
		mockTaskRepo.EXPECT().Update(ctx, gomock.Any()).Return(nil)

		input := &models.Task{
			Title:  "Updated Title",
			Status: constants.TaskStatusInProgress,
		}

		result, err := uc.UpdateTask(ctx, userID, taskID, input)

		assert.NoError(t, err)
		assert.Equal(t, "Updated Title", result.Title)
		assert.Equal(t, constants.TaskStatusInProgress, result.Status)
	})
}

func TestTaskUsecase_DeleteTask(t *testing.T) {
	ctx := context.Background()
	ownerID := uuid.New()
	creatorID := uuid.New()
	taskID := uuid.New()
	projectID := uuid.New()

	t.Run("Success_Creator", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockTaskRepo := tasks_mock.NewMockRepository(ctrl)
		mockProjectRepo := projects_mock.NewMockRepository(ctrl)
		uc := NewTaskUsecase(mockTaskRepo, mockProjectRepo)

		task := &models.Task{ID: taskID, CreatorID: creatorID, ProjectID: projectID}
		project := &models.Project{ID: projectID, OwnerID: ownerID}

		mockTaskRepo.EXPECT().GetByID(ctx, taskID).Return(task, nil)
		mockProjectRepo.EXPECT().GetByID(ctx, projectID).Return(project, nil)
		mockTaskRepo.EXPECT().Delete(ctx, taskID).Return(nil)

		err := uc.DeleteTask(ctx, creatorID, taskID)

		assert.NoError(t, err)
	})

	t.Run("Unauthorized", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockTaskRepo := tasks_mock.NewMockRepository(ctrl)
		mockProjectRepo := projects_mock.NewMockRepository(ctrl)
		uc := NewTaskUsecase(mockTaskRepo, mockProjectRepo)

		randomUser := uuid.New()
		task := &models.Task{ID: taskID, CreatorID: creatorID, ProjectID: projectID}
		project := &models.Project{ID: projectID, OwnerID: ownerID}

		mockTaskRepo.EXPECT().GetByID(ctx, taskID).Return(task, nil)
		mockProjectRepo.EXPECT().GetByID(ctx, projectID).Return(project, nil)

		err := uc.DeleteTask(ctx, randomUser, taskID)

		assert.ErrorIs(t, err, ErrUnauthorized)
	})
}
