package https

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/ocuris/flux"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/constants"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/dto"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/models"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/tasks"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/tasks/usecase"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/pkg/ctx"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/utils"
)

type TaskHandler struct {
	usecase tasks.Usecase
}

func NewHandler(api *flux.Flux, usecase tasks.Usecase, authMid flux.MiddlewareFunc) {
	handler := &TaskHandler{usecase: usecase}

	// Group routes as defined in requirements
	// Projects tasks list and creation
	projectTasks := api.Group("/projects/:id/tasks", "Tasks", authMid)
	projectTasks.GET("", ctx.Wrap(handler.List), flux.Info{
		Summary:     "List Project Tasks",
		Description: "Retrieve all tasks belonging to a specific project. Supports filtering by status and assignee.",
	}.Param("id", "path", "Project UUID", "string", true).
		Param("status", "query", "Filter by status (todo, in_progress, done)", "string", false).
		Param("assignee", "query", "Filter by Assignee UUID", "string", false).
		Response(http.StatusOK, "List of tasks", "application/json", map[string]interface{}{"tasks": []dto.TaskResponse{}}))
	projectTasks.POST("", ctx.Wrap(handler.Create), flux.Info{
		Summary:     "Create Task",
		Description: "Add a new task to a project.",
	}.Param("id", "path", "Project UUID", "string", true).
		RequestBody("Task details", dto.CreateTaskRequest{}).
		Response(http.StatusCreated, "Task created", "application/json", dto.TaskResponse{}))

	// General Task update and deletion
	generalTasks := api.Group("/tasks/:id", "Tasks", authMid)
	generalTasks.PATCH("", ctx.Wrap(handler.Update), flux.Info{
		Summary:     "Update Task",
		Description: "Update task details, status, priority, or assignee.",
	}.Param("id", "path", "Task UUID", "string", true).
		RequestBody("Updated task fields", dto.UpdateTaskRequest{}).
		Response(http.StatusOK, "Task updated", "application/json", dto.TaskResponse{}))

	generalTasks.DELETE("", ctx.Wrap(handler.Delete), flux.Info{
		Summary:     "Delete Task",
		Description: "Remove a task from the system.",
	}.Param("id", "path", "Task UUID", "string", true).
		Response(http.StatusNoContent, "Task deleted", "", nil))
}

func (h *TaskHandler) List(c *ctx.Context) error {
	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid project UUID"})
	}

	status := c.Query("status")
	assigneeIDStr := c.Query("assignee")
	var assigneeID uuid.UUID
	if assigneeIDStr != "" {
		assigneeID, _ = uuid.Parse(assigneeIDStr)
	}

	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)

	tasks, total, err := h.usecase.ListTasks(c.Request.Context(), projectID, status, assigneeID, page, limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to list tasks"})
	}

	resps := make([]dto.TaskResponse, len(tasks))
	for i, t := range tasks {
		resps[i] = dto.ToTaskResponse(&t)
	}

	return c.JSON(http.StatusOK, dto.PaginatedTasks{
		Tasks: resps,
		Meta: dto.PaginationMeta{
			Total:      total,
			Page:       page,
			Limit:      limit,
			TotalPages: utils.CalculateTotalPages(total, limit),
		},
	})
}

func (h *TaskHandler) Create(c *ctx.Context) error {
	userID, err := c.UserID()
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid project UUID"})
	}

	var req dto.CreateTaskRequest
	if err := c.BindJSON(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	task := &models.Task{
		Title:       req.Title,
		Description: req.Description,
		Status:      constants.TaskStatus(req.Status),
		Priority:    constants.TaskPriority(req.Priority),
		ProjectID:   projectID,
		AssigneeID:  req.AssigneeID,
		DueDate:     req.DueDate,
	}

	created, err := h.usecase.CreateTask(c.Request.Context(), userID, task)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create task"})
	}

	return c.JSON(http.StatusCreated, dto.ToTaskResponse(created))
}

func (h *TaskHandler) Update(c *ctx.Context) error {
	userID, err := c.UserID()
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid task UUID"})
	}

	var req dto.UpdateTaskRequest
	if err := c.BindJSON(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	input := &models.Task{
		Title:       req.Title,
		Description: req.Description,
		Status:      constants.TaskStatus(req.Status),
		Priority:    constants.TaskPriority(req.Priority),
		AssigneeID:  req.AssigneeID,
		DueDate:     req.DueDate,
	}

	updated, err := h.usecase.UpdateTask(c.Request.Context(), userID, id, input)
	if err != nil {
		if err == usecase.ErrTaskNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}

	return c.JSON(http.StatusOK, dto.ToTaskResponse(updated))
}

func (h *TaskHandler) Delete(c *ctx.Context) error {
	userID, err := c.UserID()
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid task UUID"})
	}

	err = h.usecase.DeleteTask(c.Request.Context(), userID, id)
	if err != nil {
		if err == usecase.ErrTaskNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
		}
		if err == usecase.ErrUnauthorized {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}

	return c.NoContent()
}
