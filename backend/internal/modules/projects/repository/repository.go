package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/models"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/projects"
	"gorm.io/gorm"
)

type projectRepository struct {
	db *gorm.DB
}

func NewProjectRepository(db *gorm.DB) projects.Repository {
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

func (r *projectRepository) List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Project, int64, error) {
	var projects []models.Project
	var total int64

	baseQuery := `
		FROM projects p
		LEFT JOIN tasks t ON p.id = t.project_id
		WHERE p.owner_id = ? OR t.assignee_id = ? OR t.creator_id = ?`

	// Count total distinct projects
	err := r.db.WithContext(ctx).Raw("SELECT COUNT(DISTINCT p.id) "+baseQuery, userID, userID, userID).Scan(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Fetch page
	err = r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT p.* `+baseQuery+`
		ORDER BY p.created_at DESC
		LIMIT ? OFFSET ?`, userID, userID, userID, limit, offset).Scan(&projects).Error

	if err != nil {
		return nil, 0, err
	}

	return projects, total, nil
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
		AssigneeID *uuid.UUID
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
		key := "unassigned"
		if a.AssigneeID != nil {
			key = a.AssigneeID.String()
		}
		assigneeMap[key] = a.Count
	}

	return statusMap, assigneeMap, nil
}
