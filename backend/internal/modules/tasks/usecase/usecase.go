package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/models"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/projects/repository"
	taskRepo "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/tasks/repository"
)

var (
	ErrTaskNotFound = errors.New("task not found")
	ErrUnauthorized = errors.New("unauthorized action")
)

type TaskUsecase interface {
	CreateTask(ctx context.Context, userID uuid.UUID, task *models.Task) (*models.Task, error)
	ListTasks(ctx context.Context, projectID uuid.UUID, status string, assigneeID uuid.UUID) ([]models.Task, error)
	UpdateTask(ctx context.Context, userID uuid.UUID, taskID uuid.UUID, input *models.Task) (*models.Task, error)
	DeleteTask(ctx context.Context, userID uuid.UUID, id uuid.UUID) error
}

type taskUsecase struct {
	repo        taskRepo.TaskRepository
	projectRepo repository.ProjectRepository
}

func NewTaskUsecase(repo taskRepo.TaskRepository, projectRepo repository.ProjectRepository) TaskUsecase {
	return &taskUsecase{repo: repo, projectRepo: projectRepo}
}

func (u *taskUsecase) CreateTask(ctx context.Context, userID uuid.UUID, task *models.Task) (*models.Task, error) {
	// Verify project exists
	project, err := u.projectRepo.GetByID(ctx, task.ProjectID)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return nil, errors.New("project not found")
	}

	task.CreatorID = userID
	if task.Status == "" {
		task.Status = models.TaskStatusTodo
	}
	if task.Priority == "" {
		task.Priority = models.TaskPriorityMedium
	}

	if err := u.repo.Create(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

func (u *taskUsecase) ListTasks(ctx context.Context, projectID uuid.UUID, status string, assigneeID uuid.UUID) ([]models.Task, error) {
	return u.repo.ListByProject(ctx, projectID, status, assigneeID)
}

func (u *taskUsecase) UpdateTask(ctx context.Context, userID uuid.UUID, taskID uuid.UUID, input *models.Task) (*models.Task, error) {
	task, err := u.repo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrTaskNotFound
	}

	// Update fields if provided
	if input.Title != "" {
		task.Title = input.Title
	}
	if input.Description != "" {
		task.Description = input.Description
	}
	if input.Status != "" {
		task.Status = input.Status
	}
	if input.Priority != "" {
		task.Priority = input.Priority
	}
	if input.AssigneeID != nil {
		task.AssigneeID = input.AssigneeID
	}
	if input.DueDate != nil {
		task.DueDate = input.DueDate
	}

	if err := u.repo.Update(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

func (u *taskUsecase) DeleteTask(ctx context.Context, userID uuid.UUID, id uuid.UUID) error {
	task, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if task == nil {
		return ErrTaskNotFound
	}

	project, err := u.projectRepo.GetByID(ctx, task.ProjectID)
	if err != nil {
		return err
	}

	// Delete task (project owner or task creator only)
	if task.CreatorID != userID && (project == nil || project.OwnerID != userID) {
		return ErrUnauthorized
	}

	return u.repo.Delete(ctx, id)
}
