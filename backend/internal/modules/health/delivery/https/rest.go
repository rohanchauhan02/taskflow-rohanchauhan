package https

import (
	"net/http"

	"github.com/ocuris/flux"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/health"
)

type Handler struct {
	healthUsecase health.Usecase
}

func NewHandler(api *flux.Flux, healthUsecase health.Usecase) {
	handler := &Handler{
		healthUsecase: healthUsecase,
	}
	api.GET("/health", handler.HealthCheck, flux.Doc(
		"Health Check",
		"Check the health status of the API",
		"System Health",
	))
}

func (h *Handler) HealthCheck(c *flux.Context) error {
	err := h.healthUsecase.HealthCheck()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Health check failed"})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "OK"})
}
