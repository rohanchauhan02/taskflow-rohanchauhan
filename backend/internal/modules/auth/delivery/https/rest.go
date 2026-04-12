package https

import (
	"net/http"

	"github.com/ocuris/flux"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/dto"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/auth"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/auth/usecase"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/pkg/ctx"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/utils"
)

type Handler struct {
	usecase auth.Usecase
}

func NewHandler(api *flux.Flux, usecase auth.Usecase) {
	handler := &Handler{usecase: usecase}

	auth := api.Group("/auth", "Auth")
	auth.POST("/register", ctx.Wrap(handler.Register), flux.Info{
		Summary:     "Register User",
		Description: "Create a new user account with name, email and 8+ character password.",
	}.RequestBody("User credentials", dto.RegisterRequest{}))

	auth.POST("/login", ctx.Wrap(handler.Login), flux.Info{
		Summary:     "Login User",
		Description: "Exchange credentials for a JWT access token.",
	}.RequestBody("Login credentials", dto.LoginRequest{}))
}

func (h *Handler) Register(c *ctx.Context) error {
	var req dto.RegisterRequest
	if err := c.BindJSON(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":  "validation failed",
			"fields": map[string]string{"body": "invalid JSON"},
		})
	}

	user, token, err := h.usecase.Register(c.Request.Context(), req.Name, req.Email, req.Password)
	if err != nil {
		if err == usecase.ErrUserAlreadyExists {
			return c.JSON(http.StatusConflict, utils.NewError("user already exists"))
		}
		return c.JSON(http.StatusInternalServerError, utils.NewError("internal server error"))
	}

	return c.JSON(http.StatusCreated, dto.AuthResponse{
		Token: token,
		User:  dto.ToUserResponse(user),
	})
}

func (h *Handler) Login(c *ctx.Context) error {
	var req dto.LoginRequest
	if err := c.BindJSON(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":  "validation failed",
			"fields": map[string]string{"body": "invalid JSON"},
		})
	}

	user, token, err := h.usecase.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if err == usecase.ErrInvalidCredentials {
			return c.JSON(http.StatusUnauthorized, utils.NewError("invalid email or password"))
		}
		return c.JSON(http.StatusInternalServerError, utils.NewError("internal server error"))
	}

	return c.JSON(http.StatusOK, dto.AuthResponse{
		Token: token,
		User:  dto.ToUserResponse(user),
	})
}
