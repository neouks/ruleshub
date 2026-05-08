package handler

import (
	"net/http"
	"ruleshub/internal/api/response"
	"ruleshub/internal/model"
	"ruleshub/internal/service"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	service *service.TaskService
}

func NewTaskHandler(s *service.TaskService) *TaskHandler {
	return &TaskHandler{service: s}
}

func (h *TaskHandler) List(c *gin.Context) {
	var req struct {
		Page     int64  `form:"page,default=1"`
		PageSize int64  `form:"page_size,default=10"`
		Status   string `form:"status"`
		Keyword  string `form:"keyword"`
	}
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid query parameters", err)
		return
	}

	page, pageSize, err := normalizePagination(req.Page, req.PageSize)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid pagination parameters", err)
		return
	}

	status := model.TaskStatus(req.Status)
	if status != "" &&
		status != model.TaskStatusPending &&
		status != model.TaskStatusRunning &&
		status != model.TaskStatusCompleted &&
		status != model.TaskStatusFailed {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid task status", nil)
		return
	}

	tasks, total, err := h.service.ListTasks(c.Request.Context(), page, pageSize, status, req.Keyword)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to list tasks", err)
		return
	}

	response.SuccessResponse(c, gin.H{
		"items":     tasks,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (h *TaskHandler) Create(c *gin.Context) {
	var req struct {
		Type   model.TaskType `json:"type" binding:"required"`
		RuleID string         `json:"rule_id" binding:"required"`
		Target string         `json:"target" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.Type != model.TaskTypePOC && req.Type != model.TaskTypeFingerprint {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid task type", nil)
		return
	}

	task, err := h.service.CreateTask(c.Request.Context(), req.Type, req.RuleID, req.Target)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to create task", err)
		return
	}

	response.CreatedResponse(c, gin.H{"task_id": task.ID, "status": task.Status})
}

func (h *TaskHandler) Get(c *gin.Context) {
	id := c.Param("id")
	task, err := h.service.GetTask(c.Request.Context(), id)
	if err != nil {
		if response.IsNotFound(err) {
			response.ErrorResponse(c, http.StatusNotFound, "Task not found", nil)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get task", err)
		return
	}
	if task == nil {
		response.ErrorResponse(c, http.StatusNotFound, "Task not found", nil)
		return
	}
	response.SuccessResponse(c, task)
}
