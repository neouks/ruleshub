package handler

import (
	"net/http"
	"ruleshub/internal/api/response"
	"ruleshub/internal/service"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	service *service.DashboardService
}

func NewDashboardHandler(s *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{service: s}
}

// Stats returns the dashboard statistics
// @Summary Dashboard Statistics
// @Description Get total counts of POCs, Fingerprints, and Dictionaries
// @Tags dashboard
// @Produce json
// @Success 200 {object} response.Response{data=service.DashboardStats}
// @Router /api/v1/dashboard/stats [get]
func (h *DashboardHandler) Stats(c *gin.Context) {
	stats, err := h.service.GetStats(c.Request.Context())
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get dashboard stats", err)
		return
	}
	response.SuccessResponse(c, stats)
}
