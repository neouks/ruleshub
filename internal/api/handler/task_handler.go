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
