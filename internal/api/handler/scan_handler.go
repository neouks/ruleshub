package handler

import (
	"net/http"
	"strings"

	"ruleshub/internal/api/response"
	"ruleshub/internal/scan/application"
	"ruleshub/internal/scan/domain"

	"github.com/gin-gonic/gin"
)

type ScanHandler struct {
	service *application.Service
}

func NewScanHandler(service *application.Service) *ScanHandler {
	return &ScanHandler{service: service}
}

func (h *ScanHandler) ListTools(c *gin.Context) {
	status := domain.ToolStatus(strings.TrimSpace(c.Query("status")))
	if status != "" && status != domain.ToolStatusEnabled && status != domain.ToolStatusDisabled && status != domain.ToolStatusUnloaded {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid tool status", nil)
		return
	}

	tools, err := h.service.ListTools(c.Request.Context(), status)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to list scan tools", err)
		return
	}
	response.SuccessResponse(c, gin.H{"items": tools})
}

func (h *ScanHandler) CreateTool(c *gin.Context) {
	var req domain.CreateToolInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	tool, err := h.service.CreateTool(c.Request.Context(), req)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Failed to save scan tool", err)
		return
	}
	response.CreatedResponse(c, tool)
}

func (h *ScanHandler) UpdateToolStatus(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	if name == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "Tool name is required", nil)
		return
	}

	var req struct {
		Status domain.ToolStatus `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	tool, err := h.service.SetToolStatus(c.Request.Context(), name, req.Status)
	if err != nil {
		if response.IsNotFound(err) {
			response.ErrorResponse(c, http.StatusNotFound, "Scan tool not found", nil)
			return
		}
		response.ErrorResponse(c, http.StatusBadRequest, "Failed to update scan tool status", err)
		return
	}
	response.SuccessResponse(c, tool)
}

func (h *ScanHandler) ListTasks(c *gin.Context) {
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

	status := domain.TaskStatus(strings.TrimSpace(req.Status))
	if status != "" &&
		status != domain.TaskStatusPending &&
		status != domain.TaskStatusRunning &&
		status != domain.TaskStatusCompleted &&
		status != domain.TaskStatusFailed &&
		status != domain.TaskStatusStopped {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid scan task status", nil)
		return
	}

	tasks, total, err := h.service.ListTasks(c.Request.Context(), page, pageSize, status, req.Keyword)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to list scan tasks", err)
		return
	}

	response.SuccessResponse(c, gin.H{
		"items":     tasks,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (h *ScanHandler) CreateTask(c *gin.Context) {
	var req domain.CreateTaskInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	task, err := h.service.CreateTask(c.Request.Context(), req)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Failed to create scan task", err)
		return
	}

	response.CreatedResponse(c, gin.H{
		"task_id": task.ID,
		"status":  task.Status,
		"task":    task,
	})
}

func (h *ScanHandler) GetTask(c *gin.Context) {
	id := c.Param("id")
	task, err := h.service.GetTask(c.Request.Context(), id)
	if err != nil {
		if response.IsNotFound(err) || response.IsInvalidObjectID(err) {
			response.ErrorResponse(c, http.StatusNotFound, "Scan task not found", nil)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get scan task", err)
		return
	}
	if task == nil {
		response.ErrorResponse(c, http.StatusNotFound, "Scan task not found", nil)
		return
	}
	response.SuccessResponse(c, task)
}
