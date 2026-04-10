package repository


type repository struct {
}

func NewHealthRepository() *repository {
	return &repository{}
}

func (r *repository) HealthCheck() error {
	return nil
}
