package handler

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"ruleshub/internal/api/response"
	"ruleshub/internal/model"
	"ruleshub/internal/service"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type POCHandler struct {
	service *service.POCService
}

const defaultPOCShareExpireHours = 6

var pocSortFieldAliases = map[string]string{
	"created_at":    "created_at",
	"updated_at":    "updated_at",
	"template_id":   "template_id",
	"source":        "source",
	"file_path":     "file_path",
	"name":          "info.name",
	"info.name":     "info.name",
	"severity":      "info.severity",
	"info.severity": "info.severity",
	"author":        "info.author",
	"info.author":   "info.author",
}

type POCResponse struct {
	ID         primitive.ObjectID `json:"id"`
	TemplateID string             `json:"template_id"`
	Info       model.POCInfo      `json:"info"`
	RawContent string             `json:"raw_content"`
	Source     string             `json:"source"`
	FilePath   string             `json:"file_path"`
	CreatedAt  string             `json:"created_at"`
	UpdatedAt  string             `json:"updated_at"`
}

type POCSummaryResponse struct {
	ID         primitive.ObjectID `json:"id"`
	TemplateID string             `json:"template_id"`
	Info       model.POCInfo      `json:"info"`
	Source     string             `json:"source"`
	FilePath   string             `json:"file_path"`
	CreatedAt  string             `json:"created_at"`
	UpdatedAt  string             `json:"updated_at"`
}

func NewPOCHandler(s *service.POCService) *POCHandler {
	return &POCHandler{service: s}
}

// Create godoc
// @Summary Create POC
// @Description Create a new POC with YAML content
// @Tags POC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body object{content=string,category=string,file_path=string} true "POC YAML Content"
// @Success 201 {object} response.Response{data=model.POC} "Created"
// @Failure 400 {object} response.Response "Invalid Request"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /pocs [post]
func (h *POCHandler) Create(c *gin.Context) {
	// Simple binding
	var req struct {
		Content  string `json:"content"`
		Category string `json:"category"`
		FilePath string `json:"file_path"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	filePath := strings.TrimSpace(req.FilePath)
	if filePath == "" {
		filePath = strings.TrimSpace(req.Category)
	}

	poc, err := h.service.CreatePOC(c.Request.Context(), req.Content, "api", filePath)
	if err != nil {
		if errors.Is(err, service.ErrInvalidPOCCategory) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid category path", err)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to create POC", err)
		return
	}
	response.CreatedResponse(c, toPOCResponse(poc))
}

// CreateCategory godoc
// @Summary Create POC Category
// @Description Create a new POC category directory and persist it for later use.
// @Tags POC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body object{path=string,category=string,name=string} true "Category path payload"
// @Success 201 {object} response.Response{data=object{created=bool,item=model.POCCategory}} "Created"
// @Failure 400 {object} response.Response "Invalid Request"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /pocs/categories [post]
func (h *POCHandler) CreateCategory(c *gin.Context) {
	var req struct {
		Path     string `json:"path"`
		Category string `json:"category"`
		Name     string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	categoryPath := strings.TrimSpace(req.Path)
	if categoryPath == "" {
		categoryPath = strings.TrimSpace(req.Category)
	}
	if categoryPath == "" {
		categoryPath = strings.TrimSpace(req.Name)
	}
	if categoryPath == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "Category path is required", errors.New("empty category path"))
		return
	}

	item, created, err := h.service.CreatePOCCategory(c.Request.Context(), categoryPath)
	if err != nil {
		if errors.Is(err, service.ErrInvalidPOCCategory) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid category path", err)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to create POC category", err)
		return
	}

	payload := gin.H{
		"created": created,
		"item":    item,
	}
	if created {
		response.CreatedResponse(c, payload)
		return
	}
	response.SuccessResponse(c, payload)
}

// UpdateCategory godoc
// @Summary Update POC Category
// @Description Rename a POC category path and sync related POC file_path entries.
// @Tags POC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body object{old_path=string,new_path=string,from=string,to=string} true "Category rename payload"
// @Success 200 {object} response.Response{data=object{old_path=string,new_path=string,updated_pocs=int,deleted_categories=int}} "Success"
// @Failure 400 {object} response.Response "Invalid Request"
// @Failure 404 {object} response.Response "Category Not Found"
// @Failure 409 {object} response.Response "Category Already Exists"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /pocs/categories [put]
func (h *POCHandler) UpdateCategory(c *gin.Context) {
	var req struct {
		OldPath     string `json:"old_path"`
		NewPath     string `json:"new_path"`
		From        string `json:"from"`
		To          string `json:"to"`
		OldCategory string `json:"old_category"`
		NewCategory string `json:"new_category"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	oldPath := firstNonEmpty(req.OldPath, req.From, req.OldCategory)
	newPath := firstNonEmpty(req.NewPath, req.To, req.NewCategory)
	if oldPath == "" || newPath == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "old_path and new_path are required", errors.New("missing old_path or new_path"))
		return
	}

	updatedPOCs, deletedCategories, err := h.service.UpdatePOCCategory(c.Request.Context(), oldPath, newPath)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidPOCCategory):
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid category path", err)
		case errors.Is(err, service.ErrPOCCategoryNotFound):
			response.ErrorResponse(c, http.StatusNotFound, "POC category not found", nil)
		case errors.Is(err, service.ErrPOCCategoryAlreadyExists):
			response.ErrorResponse(c, http.StatusConflict, "POC category already exists", nil)
		default:
			response.ErrorResponse(c, http.StatusInternalServerError, "Failed to update POC category", err)
		}
		return
	}

	response.SuccessResponse(c, gin.H{
		"old_path":           oldPath,
		"new_path":           newPath,
		"updated_pocs":       updatedPOCs,
		"deleted_categories": deletedCategories,
	})
}

// DeleteCategory godoc
// @Summary Delete POC Category
// @Description Delete a POC category path and remove this prefix from related POC file_path entries.
// @Tags POC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param path query string false "Category path"
// @Param request body object{path=string,category=string,name=string} false "Category delete payload (optional if path query is provided)"
// @Success 200 {object} response.Response{data=object{path=string,updated_pocs=int,deleted_categories=int}} "Success"
// @Failure 400 {object} response.Response "Invalid Request"
// @Failure 404 {object} response.Response "Category Not Found"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /pocs/categories [delete]
func (h *POCHandler) DeleteCategory(c *gin.Context) {
	categoryPath := strings.TrimSpace(c.Query("path"))
	if categoryPath == "" {
		var req struct {
			Path     string `json:"path"`
			Category string `json:"category"`
			Name     string `json:"name"`
		}
		if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
			return
		}
		categoryPath = firstNonEmpty(req.Path, req.Category, req.Name)
	}

	if categoryPath == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "Category path is required", errors.New("empty category path"))
		return
	}

	updatedPOCs, deletedCategories, err := h.service.DeletePOCCategory(c.Request.Context(), categoryPath)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidPOCCategory):
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid category path", err)
		case errors.Is(err, service.ErrPOCCategoryNotFound):
			response.ErrorResponse(c, http.StatusNotFound, "POC category not found", nil)
		default:
			response.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete POC category", err)
		}
		return
	}

	response.SuccessResponse(c, gin.H{
		"path":               categoryPath,
		"updated_pocs":       updatedPOCs,
		"deleted_categories": deletedCategories,
	})
}

// List godoc
// @Summary List POCs
// @Description List POCs with pagination, filtering and sorting
// @Tags POC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param keyword query string false "Search keyword"
// @Param category query string false "Filter by category path (file_path prefix)"
// @Param severity query string false "Filter by severity (comma-separated)"
// @Param tags query string false "Filter by tags"
// @Param sort_field query string false "Sort field"
// @Param sort_order query string false "Sort order (ascend/descend)"
// @Success 200 {object} response.Response{data=object{items=[]handler.POCSummaryResponse,total=int,page=int,page_size=int}} "Success"
// @Failure 400 {object} response.Response "Invalid Request"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /pocs [get]
func (h *POCHandler) List(c *gin.Context) {
	var req struct {
		Page      int64  `form:"page,default=1"`
		PageSize  int64  `form:"page_size,default=10"`
		Keyword   string `form:"keyword"`
		Content   string `form:"content"`
		Category  string `form:"category"`
		Severity  string `form:"severity"`
		Tags      string `form:"tags"`       // Comma separated if multiple
		Source    string `form:"source"`     // Source filter
		StartDate string `form:"start_date"` // YYYY-MM-DD
		EndDate   string `form:"end_date"`   // YYYY-MM-DD
		SortField string `form:"sort_field"`
		SortOrder string `form:"sort_order"` // "ascend" or "descend" from AntD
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
	sortField, err := normalizeSortField(req.SortField, pocSortFieldAliases)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid sort field", err)
		return
	}
	sortOrder, err := parseSortOrder(req.SortOrder)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid sort order", err)
		return
	}
	startDate, endDate, err := normalizeDateRange(req.StartDate, req.EndDate)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid date range", err)
		return
	}

	// Process tags (comma-separated)
	tags := splitCommaList(req.Tags)
	severityValues := append(collectSeverityQueryValues(c), req.Severity)
	severities := splitCommaList(severityValues...)

	pocs, total, err := h.service.ListPOCs(c.Request.Context(), page, pageSize, req.Keyword, req.Content, req.Category, severities, tags, req.Source, startDate, endDate, sortField, sortOrder)
	if err != nil {
		if errors.Is(err, service.ErrInvalidPOCCategory) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid category path", err)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to list POCs", err)
		return
	}
	items := make([]*POCSummaryResponse, 0, len(pocs))
	for _, poc := range pocs {
		items = append(items, toPOCSummaryResponse(poc))
	}

	response.SuccessResponse(c, gin.H{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// ListCategories godoc
// @Summary List POC Categories
// @Description List existing POC category directories extracted from file_path.
// @Tags POC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param keyword query string false "Filter categories by keyword (case-insensitive)"
// @Success 200 {object} response.Response{data=object{items=[]string,total=int}} "Success"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /pocs/categories [get]
func (h *POCHandler) ListCategories(c *gin.Context) {
	keyword := c.Query("keyword")
	categories, err := h.service.ListPOCCategories(c.Request.Context(), keyword)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to list POC categories", err)
		return
	}

	response.SuccessResponse(c, gin.H{
		"items": categories,
		"total": len(categories),
	})
}

// UpdateNucleiTemplates godoc
// @Summary Update Nuclei Templates
// @Description Pull latest Nuclei templates from projectdiscovery/nuclei-templates http directory and upsert them into POC storage.
// @Tags POC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=service.NucleiTemplateUpdateResult} "Success"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /pocs/nuclei-templates/update [post]
func (h *POCHandler) UpdateNucleiTemplates(c *gin.Context) {
	var req struct {
		Severity   string   `json:"severity"`
		Severities []string `json:"severities"`
	}
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	severities := splitCommaList(append(req.Severities, req.Severity)...)
	result, err := h.service.UpdateNucleiTemplates(c.Request.Context(), severities)
	if err != nil {
		if errors.Is(err, service.ErrInvalidNucleiTemplateSeverity) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid severity selection", err)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to update Nuclei templates", err)
		return
	}
	response.SuccessResponse(c, result)
}

// CheckNucleiTemplatesUpdate godoc
// @Summary Check Nuclei Template Update
// @Description Compare projectdiscovery/nuclei-templates http directory with local POC file paths and return the number of missing files.
// @Tags POC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=service.NucleiTemplateUpdateCheckResult} "Success"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /pocs/nuclei-templates/check [get]
func (h *POCHandler) CheckNucleiTemplatesUpdate(c *gin.Context) {
	severities := splitCommaList(collectSeverityQueryValues(c)...)
	result, err := h.service.CheckNucleiTemplatesUpdate(c.Request.Context(), severities)
	if err != nil {
		if errors.Is(err, service.ErrInvalidNucleiTemplateSeverity) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid severity selection", err)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to check Nuclei templates", err)
		return
	}
	response.SuccessResponse(c, result)
}

// StartNucleiTemplatesUpdate godoc
// @Summary Start Nuclei Template Update
// @Description Start a background job to pull missing Nuclei templates from the http directory.
// @Tags POC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=service.NucleiTemplateUpdateJob} "Success"
// @Failure 409 {object} response.Response "Update Already Running"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /pocs/nuclei-templates/start [post]
func (h *POCHandler) StartNucleiTemplatesUpdate(c *gin.Context) {
	var req struct {
		Severity   string   `json:"severity"`
		Severities []string `json:"severities"`
	}
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	severities := splitCommaList(append(req.Severities, req.Severity)...)
	result, err := h.service.StartNucleiTemplatesUpdate(c.Request.Context(), severities)
	if err != nil {
		if errors.Is(err, service.ErrNucleiTemplateUpdateRunning) {
			response.ErrorResponse(c, http.StatusConflict, "Nuclei template update is already running", err)
			return
		}
		if errors.Is(err, service.ErrInvalidNucleiTemplateSeverity) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid severity selection", err)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to start Nuclei template update", err)
		return
	}
	response.SuccessResponse(c, result)
}

// GetNucleiTemplatesUpdateStatus godoc
// @Summary Get Nuclei Template Update Status
// @Description Return the current or latest Nuclei template update job progress.
// @Tags POC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=service.NucleiTemplateUpdateJob} "Success"
// @Router /pocs/nuclei-templates/status [get]
func (h *POCHandler) GetNucleiTemplatesUpdateStatus(c *gin.Context) {
	result, err := h.service.GetNucleiTemplatesUpdateStatus(c.Request.Context())
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get Nuclei template update status", err)
		return
	}
	response.SuccessResponse(c, result)
}

// CancelNucleiTemplatesUpdate godoc
// @Summary Cancel Nuclei Template Update
// @Description Cancel the running Nuclei template update job.
// @Tags POC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=service.NucleiTemplateUpdateJob} "Success"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /pocs/nuclei-templates/cancel [post]
func (h *POCHandler) CancelNucleiTemplatesUpdate(c *gin.Context) {
	result, err := h.service.CancelNucleiTemplatesUpdate(c.Request.Context())
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to cancel Nuclei template update", err)
		return
	}
	response.SuccessResponse(c, result)
}

// Update godoc
// @Summary Update POC
// @Description Update an existing POC
// @Tags POC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "POC ID"
// @Param request body object{content=string} true "POC YAML Content"
// @Success 200 {object} response.Response{data=model.POC} "Success"
// @Failure 400 {object} response.Response "Invalid Request"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /pocs/{id} [put]
func (h *POCHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	poc, err := h.service.UpdatePOC(c.Request.Context(), id, req.Content)
	if err != nil {
		if response.IsNotFound(err) {
			response.ErrorResponse(c, http.StatusNotFound, "POC not found", nil)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to update POC", err)
		return
	}
	response.SuccessResponse(c, toPOCResponse(poc))
}

// Delete godoc
// @Summary Delete POC
// @Description Delete a POC by ID
// @Tags POC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "POC ID"
// @Success 200 {object} response.Response{data=object{deleted=bool,id=string}} "Success"
// @Failure 400 {object} response.Response "Invalid POC ID"
// @Failure 404 {object} response.Response "POC Not Found"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /pocs/{id} [delete]
func (h *POCHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeletePOC(c.Request.Context(), id); err != nil {
		if response.IsInvalidObjectID(err) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid POC ID", err)
			return
		}
		if response.IsNotFound(err) {
			response.ErrorResponse(c, http.StatusNotFound, "POC not found", nil)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete POC", err)
		return
	}
	response.SuccessResponse(c, gin.H{
		"deleted": true,
		"id":      id,
	})
}

// Get godoc
// @Summary Get POC Detail
// @Description Get POC details by ID
// @Tags POC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "POC ID"
// @Success 200 {object} response.Response{data=model.POC} "Success"
// @Failure 404 {object} response.Response "Not Found"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /pocs/{id} [get]
func (h *POCHandler) Get(c *gin.Context) {
	id := c.Param("id")
	poc, err := h.service.GetPOC(c.Request.Context(), id)
	if err != nil {
		if response.IsNotFound(err) {
			response.ErrorResponse(c, http.StatusNotFound, "POC not found", nil)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get POC", err)
		return
	}
	if poc == nil {
		response.ErrorResponse(c, http.StatusNotFound, "POC not found", nil)
		return
	}
	response.SuccessResponse(c, toPOCResponse(poc))
}

// CreateShare godoc
// @Summary Create POC Share Link
// @Description Create a temporary share link for a single POC. Default expiry is 6 hours.
// @Tags POC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "POC ID"
// @Param request body object{expire_hours=int,frontend_base_url=string} false "Share options"
// @Success 200 {object} response.Response{data=object{poc_id=string,share_token=string,share_url=string,share_api_url=string,expires_at=string,expire_hours=int}} "Success"
// @Failure 400 {object} response.Response "Invalid Request"
// @Failure 404 {object} response.Response "POC Not Found"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /pocs/{id}/share [post]
func (h *POCHandler) CreateShare(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		ExpireHours     *int   `json:"expire_hours"`
		FrontendBaseURL string `json:"frontend_base_url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	share, err := h.service.CreatePOCShare(c.Request.Context(), id, req.ExpireHours)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidPOCShareExpireHours):
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid expire_hours", err)
		case response.IsInvalidObjectID(err):
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid POC ID", err)
		case response.IsNotFound(err):
			response.ErrorResponse(c, http.StatusNotFound, "POC not found", nil)
		default:
			response.ErrorResponse(c, http.StatusInternalServerError, "Failed to create POC share link", err)
		}
		return
	}

	expireHours := defaultPOCShareExpireHours
	if req.ExpireHours != nil {
		expireHours = *req.ExpireHours
	}

	shareURL := buildPOCShareURL(c, req.FrontendBaseURL, id, share.Token)
	shareAPIURL := buildPOCShareAPIURL(c, id, share.Token)
	response.SuccessResponse(c, gin.H{
		"poc_id":        id,
		"share_token":   share.Token,
		"share_url":     shareURL,
		"share_api_url": shareAPIURL,
		"expires_at":    formatPOCTime(share.ExpiresAt),
		"expire_hours":  expireHours,
	})
}

// GetShared godoc
// @Summary Get Shared POC Detail
// @Description Get POC detail by share token without authentication.
// @Tags POC
// @Accept json
// @Produce json
// @Param id path string true "POC ID"
// @Param token query string true "Share token"
// @Success 200 {object} response.Response{data=object{item=handler.POCResponse,expires_at=string}} "Success"
// @Failure 400 {object} response.Response "Invalid Request"
// @Failure 404 {object} response.Response "Share Not Found"
// @Failure 410 {object} response.Response "Share Expired"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /pocs/{id}/share [get]
func (h *POCHandler) GetShared(c *gin.Context) {
	id := c.Param("id")
	token := strings.TrimSpace(c.Query("token"))
	if token == "" {
		token = strings.TrimSpace(c.Query("share_token"))
	}
	if token == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "Share token is required", errors.New("empty share token"))
		return
	}

	poc, share, err := h.service.GetSharedPOC(c.Request.Context(), id, token)
	if err != nil {
		switch {
		case response.IsInvalidObjectID(err):
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid POC ID", err)
		case errors.Is(err, service.ErrInvalidPOCShareToken):
			response.ErrorResponse(c, http.StatusNotFound, "Share link not found", nil)
		case errors.Is(err, service.ErrExpiredPOCShareToken):
			response.ErrorResponse(c, http.StatusGone, "Share link expired", err)
		case response.IsNotFound(err):
			response.ErrorResponse(c, http.StatusNotFound, "POC not found", nil)
		default:
			response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get shared POC", err)
		}
		return
	}

	response.SuccessResponse(c, gin.H{
		"item":       toPOCResponse(poc),
		"expires_at": formatPOCTime(share.ExpiresAt),
	})
}

// Test godoc
// @Summary Test POC
// @Description Run POCs against targets (M*N)
// @Tags POC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body object{poc_ids=[]string,targets=[]string} true "Test Parameters"
// @Success 200 {object} response.Response{data=object} "Success"
// @Failure 400 {object} response.Response "Invalid Request"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /pocs/test [post]
func (h *POCHandler) Test(c *gin.Context) {
	// Flexible binding to support both legacy (string) and new (array) formats
	var req struct {
		POCID   string   `json:"poc_id"`  // Legacy
		Target  string   `json:"target"`  // Legacy
		POCIDs  []string `json:"poc_ids"` // New
		Targets []string `json:"targets"` // New
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Normalize to arrays
	var finalPOCIDs []string
	var finalTargets []string

	if len(req.POCIDs) > 0 {
		finalPOCIDs = req.POCIDs
	} else if req.POCID != "" {
		finalPOCIDs = []string{req.POCID}
	}

	if len(req.Targets) > 0 {
		finalTargets = req.Targets
	} else if req.Target != "" {
		finalTargets = []string{req.Target}
	}

	if len(finalPOCIDs) == 0 || len(finalTargets) == 0 {
		response.ErrorResponse(c, http.StatusBadRequest, "POC IDs and Targets are required", nil)
		return
	}

	result, err := h.service.TestBatchPOCs(c.Request.Context(), finalPOCIDs, finalTargets)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "POC batch test failed", err)
		return
	}
	response.SuccessResponse(c, result)
}

func splitCommaList(values ...string) []string {
	var out []string
	for _, value := range values {
		if value == "" {
			continue
		}
		for _, item := range strings.Split(value, ",") {
			if trimmed := strings.TrimSpace(item); trimmed != "" {
				out = append(out, trimmed)
			}
		}
	}
	return out
}

func collectSeverityQueryValues(c *gin.Context) []string {
	if c == nil {
		return nil
	}

	values := make([]string, 0, 10)
	values = append(values, c.QueryArray("severity")...)
	values = append(values, c.QueryArray("severity[]")...)
	values = append(values, c.QueryArray("severities")...)
	values = append(values, c.QueryArray("severities[]")...)
	return values
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func toPOCResponse(poc *model.POC) *POCResponse {
	if poc == nil {
		return nil
	}

	return &POCResponse{
		ID:         poc.ID,
		TemplateID: poc.TemplateID,
		Info:       poc.Info,
		RawContent: poc.RawContent,
		Source:     poc.Source,
		FilePath:   poc.FilePath,
		CreatedAt:  formatPOCTime(poc.CreatedAt),
		UpdatedAt:  formatPOCTime(poc.UpdatedAt),
	}
}

func toPOCSummaryResponse(poc *model.POC) *POCSummaryResponse {
	if poc == nil {
		return nil
	}

	return &POCSummaryResponse{
		ID:         poc.ID,
		TemplateID: poc.TemplateID,
		Info:       poc.Info,
		Source:     poc.Source,
		FilePath:   poc.FilePath,
		CreatedAt:  formatPOCTime(poc.CreatedAt),
		UpdatedAt:  formatPOCTime(poc.UpdatedAt),
	}
}

func formatPOCTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04")
}

func buildPOCShareURL(c *gin.Context, frontendBaseURL string, pocID string, token string) string {
	base := strings.TrimSpace(frontendBaseURL)
	if base == "" {
		base = buildRequestOrigin(c)
	}
	base = strings.TrimRight(base, "/")
	return fmt.Sprintf("%s/poc/%s?share_token=%s", base, pocID, url.QueryEscape(token))
}

func buildPOCShareAPIURL(c *gin.Context, pocID string, token string) string {
	base := strings.TrimRight(buildRequestOrigin(c), "/")
	return fmt.Sprintf("%s/api/v1/pocs/%s/share?token=%s", base, pocID, url.QueryEscape(token))
}

func buildRequestOrigin(c *gin.Context) string {
	scheme := "http"
	host := ""
	if c != nil && c.Request != nil {
		if proto := firstForwardedValue(c.GetHeader("X-Forwarded-Proto")); proto != "" {
			scheme = proto
		} else if c.Request.TLS != nil {
			scheme = "https"
		}

		host = firstForwardedValue(c.GetHeader("X-Forwarded-Host"))
		if host == "" {
			host = c.Request.Host
		}
	}
	if host == "" {
		host = "localhost:8081"
	}
	return fmt.Sprintf("%s://%s", scheme, host)
}

func firstForwardedValue(value string) string {
	if value == "" {
		return ""
	}
	parts := strings.Split(value, ",")
	if len(parts) == 0 {
		return ""
	}
	return strings.TrimSpace(parts[0])
}
