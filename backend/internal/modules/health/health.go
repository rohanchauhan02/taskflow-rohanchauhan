package health


type Repository interface {
	HealthCheck() error
}


type Usecase interface {
	HealthCheck() error
}
