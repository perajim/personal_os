package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tuusuario/segundo-cerebro/internal/core/domain"
	"github.com/tuusuario/segundo-cerebro/internal/core/ports"
)

type TaskHandler struct {
	taskService ports.TaskService
}

func NewTaskHandler(taskService ports.TaskService) *TaskHandler {
	return &TaskHandler{
		taskService: taskService,
	}
}

// CreateTaskRequest representa la solicitud para crear una tarea
type CreateTaskRequest struct {
	ProjectID     *string  `json:"project_id,omitempty"`
	Title         string   `json:"title" binding:"required"`
	Description   *string  `json:"description,omitempty"`
	Priority      string   `json:"priority,omitempty"`
	DueDate       *string  `json:"due_date,omitempty"`
	EstimatedTime *int     `json:"estimated_time,omitempty"`
	Tags          []string `json:"tags,omitempty"`
}

// UpdateTaskRequest representa la solicitud para actualizar una tarea
type UpdateTaskRequest struct {
	Title         *string  `json:"title,omitempty"`
	Description   *string  `json:"description,omitempty"`
	Status        *string  `json:"status,omitempty"`
	Priority      *string  `json:"priority,omitempty"`
	DueDate       *string  `json:"due_date,omitempty"`
	EstimatedTime *int     `json:"estimated_time,omitempty"`
	ActualTime    *int     `json:"actual_time,omitempty"`
	Tags          []string `json:"tags,omitempty"`
}

// CreateTask godoc
// @Summary Create a new task
// @Description Create a new task for the authenticated user
// @Tags tasks
// @Accept json
// @Produce json
// @Param task body CreateTaskRequest true "Task data"
// @Success 201 {object} domain.Task
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /tasks [post]
func (h *TaskHandler) CreateTask(c *gin.Context) {
	userID := getUserIDFromContext(c)

	var req CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	task := domain.NewTask(userID, req.Title)
	
	if req.ProjectID != nil {
		projectID, err := uuid.Parse(*req.ProjectID)
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid project_id"})
			return
		}
		task.ProjectID = &projectID
	}

	if req.Description != nil {
		task.Description = req.Description
	}

	if req.Priority != "" {
		task.Priority = domain.TaskPriority(req.Priority)
	}

	if req.DueDate != nil {
		dueDate, err := time.Parse("2006-01-02", *req.DueDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid due_date format, use YYYY-MM-DD"})
			return
		}
		task.DueDate = &dueDate
	}

	if req.EstimatedTime != nil {
		task.EstimatedTime = req.EstimatedTime
	}

	if len(req.Tags) > 0 {
		task.Tags = req.Tags
	}

	if err := h.taskService.CreateTask(c.Request.Context(), task); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, task)
}

// GetTask godoc
// @Summary Get task by ID
// @Description Get a task by its ID
// @Tags tasks
// @Produce json
// @Param id path string true "Task ID"
// @Success 200 {object} domain.Task
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /tasks/{id} [get]
func (h *TaskHandler) GetTask(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid task id"})
		return
	}

	task, err := h.taskService.GetTask(c.Request.Context(), taskID)
	if err != nil {
		if err == domain.ErrTaskNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, task)
}

// GetUserTasks godoc
// @Summary Get user tasks
// @Description Get all tasks for the authenticated user with optional filters
// @Tags tasks
// @Produce json
// @Param status query string false "Filter by status"
// @Param priority query string false "Filter by priority"
// @Param project_id query string false "Filter by project ID"
// @Success 200 {array} domain.Task
// @Failure 500 {object} ErrorResponse
// @Router /tasks [get]
func (h *TaskHandler) GetUserTasks(c *gin.Context) {
	userID := getUserIDFromContext(c)

	filters := ports.TaskFilters{}

	// Apply query filters
	if status := c.Query("status"); status != "" {
		taskStatus := domain.TaskStatus(status)
		filters.Status = &taskStatus
	}

	if priority := c.Query("priority"); priority != "" {
		taskPriority := domain.TaskPriority(priority)
		filters.Priority = &taskPriority
	}

	if projectID := c.Query("project_id"); projectID != "" {
		pid, err := uuid.Parse(projectID)
		if err == nil {
			filters.ProjectID = &pid
		}
	}

	tasks, err := h.taskService.GetUserTasks(c.Request.Context(), userID, filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

// UpdateTask godoc
// @Summary Update task
// @Description Update a task by its ID
// @Tags tasks
// @Accept json
// @Produce json
// @Param id path string true "Task ID"
// @Param task body UpdateTaskRequest true "Task update data"
// @Success 200 {object} domain.Task
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /tasks/{id} [put]
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid task id"})
		return
	}

	var req UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	task, err := h.taskService.GetTask(c.Request.Context(), taskID)
	if err != nil {
		if err == domain.ErrTaskNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	// Update fields
	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = req.Description
	}
	if req.Status != nil {
		task.Status = domain.TaskStatus(*req.Status)
	}
	if req.Priority != nil {
		task.Priority = domain.TaskPriority(*req.Priority)
	}
	if req.EstimatedTime != nil {
		task.EstimatedTime = req.EstimatedTime
	}
	if req.ActualTime != nil {
		task.ActualTime = req.ActualTime
	}
	if len(req.Tags) > 0 {
		task.Tags = req.Tags
	}

	if err := h.taskService.UpdateTask(c.Request.Context(), task); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, task)
}

// DeleteTask godoc
// @Summary Delete task
// @Description Delete a task by its ID
// @Tags tasks
// @Param id path string true "Task ID"
// @Success 204
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /tasks/{id} [delete]
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid task id"})
		return
	}

	if err := h.taskService.DeleteTask(c.Request.Context(), taskID); err != nil {
		if err == domain.ErrTaskNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// GetTaskStats godoc
// @Summary Get task statistics
// @Description Get statistics for user's tasks
// @Tags tasks
// @Produce json
// @Success 200 {object} ports.TaskStats
// @Failure 500 {object} ErrorResponse
// @Router /tasks/stats [get]
func (h *TaskHandler) GetTaskStats(c *gin.Context) {
	userID := getUserIDFromContext(c)

	stats, err := h.taskService.GetTaskStats(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// Helper function to get user ID from context
func getUserIDFromContext(c *gin.Context) uuid.UUID {
	userID, exists := c.Get("user_id")
	if !exists {
		return uuid.Nil
	}
	
	if id, ok := userID.(uuid.UUID); ok {
		return id
	}
	
	return uuid.Nil
}

// ErrorResponse representa una respuesta de error
type ErrorResponse struct {
	Error string `json:"error"`
}
