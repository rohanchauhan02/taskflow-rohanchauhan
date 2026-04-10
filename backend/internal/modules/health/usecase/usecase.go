package usecase

import "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/health"

type usecase struct {
	repo health.Repository
}

func NewHealthUsecase(repo health.Repository) health.Usecase {
	return &usecase{repo: repo}
}

func (u *usecase) HealthCheck() error {
	return u.repo.HealthCheck()
}
