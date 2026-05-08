package handler

import (
	"fmt"
	"net/http"
	"regexp"
	"ruleshub/internal/api/response"
	"ruleshub/internal/service"

	"github.com/gin-gonic/gin"
)

type FingerprintHandler struct {
	service *service.FingerprintService
}

var fingerprintSortFieldAliases = map[string]string{
	"created_at": "created_at",
	"updated_at": "updated_at",
	"name":       "name",
}

func NewFingerprintHandler(s *service.FingerprintService) *FingerprintHandler {
	return &FingerprintHandler{service: s}
}

func (h *FingerprintHandler) Create(c *gin.Context) {
	var req struct {
		Name      string   `json:"name" binding:"required"`
		DSL       []string `json:"dsl" binding:"required"`
		Tags      []string `json:"tags"`
		Path      []string `json:"path"`
		Condition string   `json:"condition"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if !isValidFingerprintName(req.Name) {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid name format: special characters \",/' are not allowed", fmt.Errorf("invalid name"))
		return
	}

	fp, err := h.service.CreateFingerprint(c.Request.Context(), req.Name, req.DSL, req.Tags, req.Path, req.Condition)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to create fingerprint", err)
		return
	}
	response.CreatedResponse(c, fp)
}

func (h *FingerprintHandler) List(c *gin.Context) {
	var req struct {
		Page      int64  `form:"page,default=1"`
		PageSize  int64  `form:"page_size,default=10"`
		Keyword   string `form:"keyword"`
		SortField string `form:"sort_field"`
		SortOrder string `form:"sort_order"`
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
	sortField, err := normalizeSortField(req.SortField, fingerprintSortFieldAliases)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid sort field", err)
		return
	}
	sortOrder, err := parseSortOrder(req.SortOrder)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid sort order", err)
		return
	}

	fps, total, err := h.service.ListFingerprints(c.Request.Context(), page, pageSize, req.Keyword, sortField, sortOrder)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to list fingerprints", err)
		return
	}
	response.SuccessResponse(c, gin.H{
		"items":     fps,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (h *FingerprintHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Name      *string   `json:"name"`
		DSL       *[]string `json:"dsl"`
		Tags      *[]string `json:"tags"`
		Path      *[]string `json:"path"`
		Condition *string   `json:"condition"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.Name != nil && !isValidFingerprintName(*req.Name) {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid name format: special characters \",/' are not allowed", fmt.Errorf("invalid name"))
		return
	}

	fp, err := h.service.UpdateFingerprint(c.Request.Context(), id, service.FingerprintUpdateInput{
		Name:      req.Name,
		DSL:       req.DSL,
		Tags:      req.Tags,
		Path:      req.Path,
		Condition: req.Condition,
	})
	if err != nil {
		if response.IsNotFound(err) {
			response.ErrorResponse(c, http.StatusNotFound, "Fingerprint not found", nil)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to update fingerprint", err)
		return
	}
	response.SuccessResponse(c, fp)
}

func (h *FingerprintHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteFingerprint(c.Request.Context(), id); err != nil {
		if response.IsInvalidObjectID(err) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid Fingerprint ID", err)
			return
		}
		if response.IsNotFound(err) {
			response.ErrorResponse(c, http.StatusNotFound, "Fingerprint not found", nil)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete fingerprint", err)
		return
	}
	response.SuccessResponse(c, gin.H{
		"deleted": true,
		"id":      id,
	})
}

func (h *FingerprintHandler) Get(c *gin.Context) {
	id := c.Param("id")
	fp, err := h.service.GetFingerprint(c.Request.Context(), id)
	if err != nil {
		if response.IsNotFound(err) {
			response.ErrorResponse(c, http.StatusNotFound, "Fingerprint not found", nil)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get fingerprint", err)
		return
	}
	if fp == nil {
		response.ErrorResponse(c, http.StatusNotFound, "Fingerprint not found", nil)
		return
	}
	response.SuccessResponse(c, fp)
}

func (h *FingerprintHandler) Test(c *gin.Context) {
	var req struct {
		FingerprintID string `json:"fingerprint_id"`
		Target        string `json:"target"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	result, err := h.service.TestFingerprint(c.Request.Context(), req.FingerprintID, req.Target)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Fingerprint test failed", err)
		return
	}
	response.SuccessResponse(c, gin.H{"result": result})
}

func isValidFingerprintName(name string) bool {
	matched, _ := regexp.MatchString(`[",/']`, name)
	return !matched
}
