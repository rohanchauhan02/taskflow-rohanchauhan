package tasks

import (
	"context"

	"github.com/google/uuid"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/models"
)

//go:generate mockgen -destination=../../../files/mocks/tasks/repository_mock.go -package=tasks_mock github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/tasks Repository
type Repository interface {
	Create(ctx context.Context, task *models.Task) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Task, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, status string, assigneeID uuid.UUID, limit, offset int) ([]models.Task, int64, error)
	Update(ctx context.Context, task *models.Task) error
	Delete(ctx context.Context, id uuid.UUID) error
}

//go:generate mockgen -destination=../../../files/mocks/tasks/usecase_mock.go -package=tasks_mock github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/tasks Usecase
type Usecase interface {
	CreateTask(ctx context.Context, userID uuid.UUID, task *models.Task) (*models.Task, error)
	ListTasks(ctx context.Context, projectID uuid.UUID, status string, assigneeID uuid.UUID, page, limit int) ([]models.Task, int64, error)
	UpdateTask(ctx context.Context, userID uuid.UUID, taskID uuid.UUID, input *models.Task) (*models.Task, error)
	DeleteTask(ctx context.Context, userID uuid.UUID, id uuid.UUID) error
}
