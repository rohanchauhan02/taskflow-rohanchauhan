package projects

import (
	"context"

	"github.com/google/uuid"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/models"
)

//go:generate mockgen -destination=../../../files/mocks/projects/repository_mock.go -package=projects_mock github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/projects Repository
type Repository interface {
	Create(ctx context.Context, project *models.Project) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Project, error)
	List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Project, int64, error)
	Update(ctx context.Context, project *models.Project) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetStats(ctx context.Context, id uuid.UUID) (map[string]int64, map[string]int64, error)
}

//go:generate mockgen -destination=../../../files/mocks/projects/usecase_mock.go -package=projects_mock github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/projects Usecase
type Usecase interface {
	CreateProject(ctx context.Context, userID uuid.UUID, name, description string) (*models.Project, error)
	GetProject(ctx context.Context, userID uuid.UUID, projectID uuid.UUID) (*models.Project, []models.Task, error)
	ListProjects(ctx context.Context, userID uuid.UUID, page, limit int) ([]models.Project, int64, error)
	UpdateProject(ctx context.Context, userID uuid.UUID, projectID uuid.UUID, name, description string) (*models.Project, error)
	DeleteProject(ctx context.Context, userID uuid.UUID, projectID uuid.UUID) error
	GetProjectStats(ctx context.Context, userID uuid.UUID, projectID uuid.UUID) (map[string]int64, map[string]int64, error)
}
