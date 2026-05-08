package handler

import (
	"errors"
	"io"
	"net/http"
	"ruleshub/internal/api/response"
	"ruleshub/internal/service"
	"strings"

	"github.com/gin-gonic/gin"
)

type DictionaryHandler struct {
	service *service.DictionaryService
}

func NewDictionaryHandler(s *service.DictionaryService) *DictionaryHandler {
	return &DictionaryHandler{service: s}
}

func (h *DictionaryHandler) Create(c *gin.Context) {
	var req struct {
		Name        string   `json:"name" binding:"required"`
		Category    string   `json:"category"`
		Type        string   `json:"type"`
		Description string   `json:"description"`
		Content     []string `json:"content"`
		ContentText string   `json:"content_text"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	category := firstNonEmptyString(req.Category, req.Type)
	if category == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "Dictionary category is required", errors.New("empty dictionary category"))
		return
	}
	content, contentText := normalizeDictionaryContentInput(req.Content, req.ContentText)
	if len(content) == 0 {
		response.ErrorResponse(c, http.StatusBadRequest, "Dictionary content is required", errors.New("empty dictionary content"))
		return
	}

	dict, err := h.service.CreateDictionary(c.Request.Context(), req.Name, category, req.Description, content, contentText)
	if err != nil {
		if errors.Is(err, service.ErrInvalidDictionaryCategory) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid dictionary category", err)
			return
		}
		if errors.Is(err, service.ErrInvalidDictionaryContent) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid dictionary content", err)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to create dictionary", err)
		return
	}
	response.CreatedResponse(c, dict)
}

func (h *DictionaryHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Name        string   `json:"name" binding:"required"`
		Category    string   `json:"category"`
		Type        string   `json:"type"`
		Description string   `json:"description"`
		Content     []string `json:"content"`
		ContentText string   `json:"content_text"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	category := firstNonEmptyString(req.Category, req.Type)
	if category == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "Dictionary category is required", errors.New("empty dictionary category"))
		return
	}
	content, contentText := normalizeDictionaryContentInput(req.Content, req.ContentText)
	if len(content) == 0 {
		response.ErrorResponse(c, http.StatusBadRequest, "Dictionary content is required", errors.New("empty dictionary content"))
		return
	}

	dict, err := h.service.UpdateDictionary(c.Request.Context(), id, req.Name, category, req.Description, content, contentText)
	if err != nil {
		if errors.Is(err, service.ErrInvalidDictionaryCategory) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid dictionary category", err)
			return
		}
		if errors.Is(err, service.ErrInvalidDictionaryContent) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid dictionary content", err)
			return
		}
		if response.IsNotFound(err) {
			response.ErrorResponse(c, http.StatusNotFound, "Dictionary not found", nil)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to update dictionary", err)
		return
	}
	response.SuccessResponse(c, dict)
}

func (h *DictionaryHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteDictionary(c.Request.Context(), id); err != nil {
		if response.IsInvalidObjectID(err) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid Dictionary ID", err)
			return
		}
		if response.IsNotFound(err) {
			response.ErrorResponse(c, http.StatusNotFound, "Dictionary not found", nil)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete dictionary", err)
		return
	}
	response.SuccessResponse(c, gin.H{
		"deleted": true,
		"id":      id,
	})
}

func (h *DictionaryHandler) List(c *gin.Context) {
	var req struct {
		Page     int64  `form:"page,default=1"`
		PageSize int64  `form:"page_size,default=10"`
		Keyword  string `form:"keyword"`
		Category string `form:"category"`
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

	dicts, total, err := h.service.ListDictionaries(c.Request.Context(), page, pageSize, req.Keyword, req.Category)
	if err != nil {
		if errors.Is(err, service.ErrInvalidDictionaryCategory) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid dictionary category", err)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to list dictionaries", err)
		return
	}
	response.SuccessResponse(c, gin.H{"data": dicts, "items": dicts, "total": total, "page": page, "page_size": pageSize})
}

func (h *DictionaryHandler) Get(c *gin.Context) {
	id := c.Param("id")
	dict, err := h.service.GetDictionary(c.Request.Context(), id)
	if err != nil {
		if response.IsNotFound(err) {
			response.ErrorResponse(c, http.StatusNotFound, "Dictionary not found", nil)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get dictionary", err)
		return
	}
	if dict == nil {
		response.ErrorResponse(c, http.StatusNotFound, "Dictionary not found", nil)
		return
	}
	response.SuccessResponse(c, dict)
}

func (h *DictionaryHandler) ListCategories(c *gin.Context) {
	keyword := c.Query("keyword")
	categories, err := h.service.ListDictionaryCategories(c.Request.Context(), keyword)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to list dictionary categories", err)
		return
	}

	response.SuccessResponse(c, gin.H{
		"items": categories,
		"total": len(categories),
	})
}

func (h *DictionaryHandler) CreateCategory(c *gin.Context) {
	var req struct {
		Name     string `json:"name"`
		Category string `json:"category"`
		Type     string `json:"type"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	name := firstNonEmptyString(req.Name, req.Category, req.Type)
	if name == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "Category name is required", errors.New("empty category name"))
		return
	}

	item, created, err := h.service.CreateDictionaryCategory(c.Request.Context(), name)
	if err != nil {
		if errors.Is(err, service.ErrInvalidDictionaryCategory) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid dictionary category", err)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to create dictionary category", err)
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

func (h *DictionaryHandler) UpdateCategory(c *gin.Context) {
	var req struct {
		OldName     string `json:"old_name"`
		NewName     string `json:"new_name"`
		From        string `json:"from"`
		To          string `json:"to"`
		OldCategory string `json:"old_category"`
		NewCategory string `json:"new_category"`
		OldType     string `json:"old_type"`
		NewType     string `json:"new_type"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	oldName := firstNonEmptyString(req.OldName, req.From, req.OldCategory, req.OldType)
	newName := firstNonEmptyString(req.NewName, req.To, req.NewCategory, req.NewType)
	if oldName == "" || newName == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "old_name and new_name are required", errors.New("missing old_name or new_name"))
		return
	}

	updatedDictionaries, err := h.service.UpdateDictionaryCategory(c.Request.Context(), oldName, newName)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidDictionaryCategory):
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid dictionary category", err)
		case errors.Is(err, service.ErrDictionaryCategoryNotFound):
			response.ErrorResponse(c, http.StatusNotFound, "Dictionary category not found", nil)
		case errors.Is(err, service.ErrDictionaryCategoryAlreadyExists):
			response.ErrorResponse(c, http.StatusConflict, "Dictionary category already exists", nil)
		default:
			response.ErrorResponse(c, http.StatusInternalServerError, "Failed to update dictionary category", err)
		}
		return
	}

	response.SuccessResponse(c, gin.H{
		"old_name":             oldName,
		"new_name":             newName,
		"updated_dictionaries": updatedDictionaries,
	})
}

func (h *DictionaryHandler) DeleteCategory(c *gin.Context) {
	name := strings.TrimSpace(c.Query("name"))
	if name == "" {
		var req struct {
			Name     string `json:"name"`
			Category string `json:"category"`
			Type     string `json:"type"`
		}
		if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
			return
		}
		name = firstNonEmptyString(req.Name, req.Category, req.Type)
	}

	if name == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "Category name is required", errors.New("empty category name"))
		return
	}

	if err := h.service.DeleteDictionaryCategory(c.Request.Context(), name); err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidDictionaryCategory):
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid dictionary category", err)
		case errors.Is(err, service.ErrDictionaryCategoryNotFound):
			response.ErrorResponse(c, http.StatusNotFound, "Dictionary category not found", nil)
		case errors.Is(err, service.ErrDictionaryCategoryInUse):
			response.ErrorResponse(c, http.StatusConflict, "Dictionary category is in use", err)
		default:
			response.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete dictionary category", err)
		}
		return
	}

	response.SuccessResponse(c, gin.H{
		"deleted": true,
		"name":    name,
	})
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func normalizeDictionaryContentInput(content []string, contentText string) ([]string, string) {
	if strings.TrimSpace(contentText) != "" {
		contentText = strings.ReplaceAll(contentText, "\r\n", "\n")
		contentText = strings.ReplaceAll(contentText, "\r", "\n")
		lines := strings.Split(contentText, "\n")
		content = make([]string, 0, len(lines))
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			content = append(content, line)
		}
		return content, strings.Join(content, "\n")
	}

	normalized := make([]string, 0, len(content))
	for _, line := range content {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		normalized = append(normalized, line)
	}
	return normalized, strings.Join(normalized, "\n")
}
