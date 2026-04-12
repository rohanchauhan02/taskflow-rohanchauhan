package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/models"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/projects"
	taskRepo "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/tasks"
)

var (
	ErrProjectNotFound = errors.New("project not found")
	ErrUnauthorized    = errors.New("unauthorized action")
)

type projectUsecase struct {
	repo     projects.Repository
	taskRepo taskRepo.Repository
}

func NewProjectUsecase(repo projects.Repository, taskRepo taskRepo.Repository) projects.Usecase {
	return &projectUsecase{repo: repo, taskRepo: taskRepo}
}

func (u *projectUsecase) CreateProject(ctx context.Context, userID uuid.UUID, name, description string) (*models.Project, error) {
	project := &models.Project{
		Name:        name,
		Description: description,
		OwnerID:     userID,
	}

	if err := u.repo.Create(ctx, project); err != nil {
		return nil, err
	}

	return project, nil
}

func (u *projectUsecase) GetProject(ctx context.Context, userID uuid.UUID, id uuid.UUID) (*models.Project, []models.Task, error) {
	project, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if project == nil {
		return nil, nil, ErrProjectNotFound
	}

	tasks, _, err := u.taskRepo.ListByProject(ctx, id, "", uuid.Nil, 100, 0)
	if err != nil {
		return nil, nil, err
	}

	return project, tasks, nil
}

func (u *projectUsecase) ListProjects(ctx context.Context, userID uuid.UUID, page, limit int) ([]models.Project, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit
	return u.repo.List(ctx, userID, limit, offset)
}

func (u *projectUsecase) UpdateProject(ctx context.Context, userID uuid.UUID, id uuid.UUID, name, description string) (*models.Project, error) {
	project, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return nil, ErrProjectNotFound
	}

	if project.OwnerID != userID {
		return nil, ErrUnauthorized
	}

	if name != "" {
		project.Name = name
	}
	project.Description = description

	if err := u.repo.Update(ctx, project); err != nil {
		return nil, err
	}

	return project, nil
}

func (u *projectUsecase) DeleteProject(ctx context.Context, userID uuid.UUID, id uuid.UUID) error {
	project, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if project == nil {
		return ErrProjectNotFound
	}

	if project.OwnerID != userID {
		return ErrUnauthorized
	}

	return u.repo.Delete(ctx, id)
}

func (u *projectUsecase) GetProjectStats(ctx context.Context, userID uuid.UUID, id uuid.UUID) (map[string]int64, map[string]int64, error) {
	project, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if project == nil {
		return nil, nil, ErrProjectNotFound
	}

	// Any user who has access to the project can see stats
	return u.repo.GetStats(ctx, id)
}
