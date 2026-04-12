package https

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/ocuris/flux"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/dto"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/projects"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/projects/usecase"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/pkg/ctx"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/utils"
)

type ProjectHandler struct {
	usecase projects.Usecase
}

func NewHandler(api *flux.Flux, usecase projects.Usecase, authMid flux.MiddlewareFunc) {
	handler := &ProjectHandler{usecase: usecase}

	projects := api.Group("/projects", "Projects", authMid)

	projects.GET("", ctx.Wrap(handler.List), flux.Info{
		Summary:     "List Projects",
		Description: "Retrieve all projects owned/created by or assigned to the authenticated user.",
	}.Response(http.StatusOK, "List of projects", "application/json", map[string]interface{}{"projects": []dto.ProjectResponse{}}))

	projects.POST("", ctx.Wrap(handler.Create), flux.Info{
		Summary:     "Create Project",
		Description: "Create a new project workspace.",
	}.RequestBody("Project details", dto.CreateProjectRequest{}).
		Response(http.StatusCreated, "Project created", "application/json", dto.ProjectResponse{}))

	projects.GET("/:id", ctx.Wrap(handler.Get), flux.Info{
		Summary:     "Get Project Details",
		Description: "Retrieve details of a specific project, including its tasks.",
	}.Param("id", "path", "Project UUID", "string", true).
		Response(http.StatusOK, "Project details with tasks", "application/json", dto.ProjectResponse{}))

	projects.PATCH("/:id", ctx.Wrap(handler.Update), flux.Info{
		Summary:     "Update Project",
		Description: "Modify project name or description.",
	}.Param("id", "path", "Project UUID", "string", true).
		RequestBody("Updated project details", dto.UpdateProjectRequest{}).
		Response(http.StatusOK, "Project updated", "application/json", dto.ProjectResponse{}))

	projects.DELETE("/:id", ctx.Wrap(handler.Delete), flux.Info{
		Summary:     "Delete Project",
		Description: "Remove a project and all its associated tasks.",
	}.Param("id", "path", "Project UUID", "string", true).
		Response(http.StatusNoContent, "Project deleted", "", nil))

	projects.GET("/:id/stats", ctx.Wrap(handler.Stats), flux.Info{
		Summary:     "Get Project Stats",
		Description: "Generate analytics for a project, including tasks count by status and assignee.",
	}.Param("id", "path", "Project UUID", "string", true).
		Response(http.StatusOK, "Project statistics", "application/json", dto.ProjectStats{}))
}

func (h *ProjectHandler) List(c *ctx.Context) error {
	userID, err := c.UserID()
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)

	projects, total, err := h.usecase.ListProjects(c.Request.Context(), userID, page, limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to list projects"})
	}

	resps := make([]dto.ProjectResponse, len(projects))
	for i, p := range projects {
		resps[i] = dto.ToProjectResponse(&p, nil)
	}

	return c.JSON(http.StatusOK, dto.PaginatedProjects{
		Projects: resps,
		Meta: dto.PaginationMeta{
			Total:      total,
			Page:       page,
			Limit:      limit,
			TotalPages: utils.CalculateTotalPages(total, limit),
		},
	})
}

func (h *ProjectHandler) Create(c *ctx.Context) error {
	userID, err := c.UserID()
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	var req dto.CreateProjectRequest
	if err := c.BindJSON(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	project, err := h.usecase.CreateProject(c.Request.Context(), userID, req.Name, req.Description)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, utils.NewError("failed to create project"))
	}

	return c.JSON(http.StatusCreated, dto.ToProjectResponse(project, nil))
}

func (h *ProjectHandler) Get(c *ctx.Context) error {
	userID, err := c.UserID()
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid UUID"})
	}

	project, tasks, err := h.usecase.GetProject(c.Request.Context(), userID, id)
	if err != nil {
		if err == usecase.ErrProjectNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get project"})
	}

	return c.JSON(http.StatusOK, dto.ToProjectResponse(project, tasks))
}

func (h *ProjectHandler) Update(c *ctx.Context) error {
	userID, err := c.UserID()
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid UUID"})
	}

	var req dto.UpdateProjectRequest
	if err := c.BindJSON(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	project, err := h.usecase.UpdateProject(c.Request.Context(), userID, id, req.Name, req.Description)
	if err != nil {
		if err == usecase.ErrProjectNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
		}
		if err == usecase.ErrUnauthorized {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}

	return c.JSON(http.StatusOK, dto.ToProjectResponse(project, nil))
}

func (h *ProjectHandler) Delete(c *ctx.Context) error {
	userID, err := c.UserID()
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid UUID"})
	}

	err = h.usecase.DeleteProject(c.Request.Context(), userID, id)
	if err != nil {
		if err == usecase.ErrProjectNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
		}
		if err == usecase.ErrUnauthorized {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}

	return c.NoContent()
}

func (h *ProjectHandler) Stats(c *ctx.Context) error {
	userID, err := c.UserID()
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid UUID"})
	}

	byStatus, byAssignee, err := h.usecase.GetProjectStats(c.Request.Context(), userID, id)
	if err != nil {
		if err == usecase.ErrProjectNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}

	return c.JSON(http.StatusOK, dto.ProjectStats{
		ByStatus:   byStatus,
		ByAssignee: byAssignee,
	})
}
