package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/models"
	"gorm.io/gorm"
)

type ProjectRepository interface {
	Create(ctx context.Context, project *models.Project) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Project, error)
	List(ctx context.Context, userID uuid.UUID) ([]models.Project, error)
	Update(ctx context.Context, project *models.Project) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetStats(ctx context.Context, id uuid.UUID) (map[string]int64, map[string]int64, error)
}

type projectRepository struct {
	db *gorm.DB
}

func NewProjectRepository(db *gorm.DB) ProjectRepository {
	return &projectRepository{db: db}
}

func (r *projectRepository) Create(ctx context.Context, project *models.Project) error {
	return r.db.WithContext(ctx).Create(project).Error
}

func (r *projectRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Project, error) {
	var project models.Project
	err := r.db.WithContext(ctx).First(&project, "id = ?", id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &project, nil
}

func (r *projectRepository) List(ctx context.Context, userID uuid.UUID) ([]models.Project, error) {
	var projects []models.Project
	// List projects current user owns OR has tasks in
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT p.*
		FROM projects p
		LEFT JOIN tasks t ON p.id = t.project_id
		WHERE p.owner_id = ? OR t.assignee_id = ? OR t.creator_id = ?
		ORDER BY p.created_at DESC`, userID, userID, userID).Scan(&projects).Error
	if err != nil {
		return nil, err
	}
	return projects, nil
}

func (r *projectRepository) Update(ctx context.Context, project *models.Project) error {
	return r.db.WithContext(ctx).Save(project).Error
}

func (r *projectRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Project{}, "id = ?", id).Error
}

func (r *projectRepository) GetStats(ctx context.Context, id uuid.UUID) (map[string]int64, map[string]int64, error) {
	var statusStats []struct {
		Status string
		Count  int64
	}
	err := r.db.WithContext(ctx).Model(&models.Task{}).
		Select("status, count(*) as count").
		Where("project_id = ?", id).
		Group("status").
		Scan(&statusStats).Error
	if err != nil {
		return nil, nil, err
	}

	var assigneeStats []struct {
		AssigneeID uuid.UUID
		Count      int64
	}
	err = r.db.WithContext(ctx).Model(&models.Task{}).
		Select("assignee_id, count(*) as count").
		Where("project_id = ?", id).
		Group("assignee_id").
		Scan(&assigneeStats).Error
	if err != nil {
		return nil, nil, err
	}

	statusMap := make(map[string]int64)
	for _, s := range statusStats {
		statusMap[s.Status] = s.Count
	}

	assigneeMap := make(map[string]int64)
	for _, a := range assigneeStats {
		assigneeMap[a.AssigneeID.String()] = a.Count
	}

	return statusMap, assigneeMap, nil
}
