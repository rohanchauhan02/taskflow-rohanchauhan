package health


//go:generate mockgen -destination=../../../files/mocks/health/repository_mock.go -package=health_mock github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/health Repository
type Repository interface {
	HealthCheck() error
}

//go:generate mockgen -destination=../../../files/mocks/health/usecase_mock.go -package=health_mock github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/health Usecase
type Usecase interface {
	HealthCheck() error
}
