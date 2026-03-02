package handler

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"ruleshub/internal/api/response"
	"ruleshub/internal/model"
	"ruleshub/internal/service"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"gopkg.in/yaml.v3"
)

type ImportHandler struct {
	pocService  *service.POCService
	fpService   *service.FingerprintService
	dictService *service.DictionaryService
}

type ExportPOCsRequest struct {
	IDs        []string `json:"ids"`
	Keyword    string   `json:"keyword"`
	Content    string   `json:"content"`
	Category   string   `json:"category"`
	Severity   string   `json:"severity"`
	Severities []string `json:"severities"`
	Tags       []string `json:"tags"`
	Source     string   `json:"source"`
	StartDate  string   `json:"start_date"`
	EndDate    string   `json:"end_date"`
	SortField  string   `json:"sort_field"`
	SortOrder  string   `json:"sort_order"`
}

func NewImportHandler(pocService *service.POCService, fpService *service.FingerprintService, dictService *service.DictionaryService) *ImportHandler {
	return &ImportHandler{
		pocService:  pocService,
		fpService:   fpService,
		dictService: dictService,
	}
}

func (h *ImportHandler) readFileContent(c *gin.Context) ([]byte, error) {
	file, err := c.FormFile("file")
	if err != nil {
		return nil, fmt.Errorf("file upload failed: %w", err)
	}

	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	return io.ReadAll(src)
}

func (h *ImportHandler) ImportPOCs(c *gin.Context) {
	content, err := h.readFileContent(c)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	zipReader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid ZIP file", err)
		return
	}

	importedCount := 0
	duplicateCount := 0

	type ImportError struct {
		File  string `json:"file"`
		Error string `json:"error"`
	}
	var failures []ImportError

	for _, file := range zipReader.File {
		if file.FileInfo().IsDir() {
			continue
		}

		ext := strings.ToLower(filepath.Ext(file.Name))
		if ext != ".yaml" && ext != ".yml" {
			continue
		}

		f, err := file.Open()
		if err != nil {
			failures = append(failures, ImportError{File: file.Name, Error: "failed to open file"})
			continue
		}

		fileContent, err := io.ReadAll(f)
		f.Close()
		if err != nil {
			failures = append(failures, ImportError{File: file.Name, Error: "failed to read file"})
			continue
		}

		_, err = h.pocService.CreatePOC(c.Request.Context(), string(fileContent), "import_upload", file.Name)
		if err != nil {
			if isDuplicateKeyError(err) {
				duplicateCount++
				continue
			}
			failures = append(failures, ImportError{File: file.Name, Error: err.Error()})
			continue
		}
		importedCount++
	}

	msg := buildImportSummaryMsg(importedCount, len(failures), duplicateCount)
	c.JSON(http.StatusOK, response.Response{
		Code: 200,
		Msg:  msg,
		Data: gin.H{
			"message":    msg,
			"imported":   importedCount,
			"failed":     len(failures),
			"duplicates": duplicateCount,
			"errors":     failures,
		},
	})
}

func buildImportSummaryMsg(imported, failed, duplicates int) string {
	return fmt.Sprintf("导入成功：%d，导入失败：%d，重复文件：%d", imported, failed, duplicates)
}

func isDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}
	return mongo.IsDuplicateKeyError(err)
}

func (h *ImportHandler) ExportPOCs(c *gin.Context) {
	req, err := parseExportPOCsRequest(c)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid export request", err)
		return
	}

	sortOrder := -1
	if req.SortOrder == "ascend" {
		sortOrder = 1
	}

	var pocs []*model.POC
	if len(req.IDs) > 0 {
		pocs = make([]*model.POC, 0, len(req.IDs))
		for _, id := range req.IDs {
			if _, err := primitive.ObjectIDFromHex(id); err != nil {
				response.ErrorResponse(c, http.StatusBadRequest, "Invalid POC ID format", fmt.Errorf("invalid id: %s", id))
				return
			}

			poc, err := h.pocService.GetPOC(c.Request.Context(), id)
			if err != nil {
				if response.IsNotFound(err) {
					response.ErrorResponse(c, http.StatusNotFound, "POC not found", fmt.Errorf("id: %s", id))
					return
				}
				response.ErrorResponse(c, http.StatusInternalServerError, "Failed to export POCs", err)
				return
			}
			pocs = append(pocs, poc)
		}
	} else {
		const pageSize int64 = 1000
		page := int64(1)
		for {
			batch, total, err := h.pocService.ListPOCs(
				c.Request.Context(),
				page,
				pageSize,
				req.Keyword,
				req.Content,
				req.Category,
				req.Severities,
				req.Tags,
				req.Source,
				req.StartDate,
				req.EndDate,
				req.SortField,
				sortOrder,
			)
			if err != nil {
				response.ErrorResponse(c, http.StatusInternalServerError, "Failed to export POCs", err)
				return
			}

			pocs = append(pocs, batch...)

			if len(batch) == 0 || int64(len(pocs)) >= total {
				break
			}
			page++
		}
	}

	buf := new(bytes.Buffer)
	w := zip.NewWriter(buf)

	for _, poc := range pocs {
		filename := ""
		if poc.FilePath != "" {
			// zip 规范使用正斜杠
			filename = filepath.ToSlash(poc.FilePath)
		} else {
			// 兼容 API 创建未携带 FilePath 的情况
			filename = strings.TrimSpace(poc.TemplateID)
			if filename == "" {
				filename = strings.TrimSpace(poc.Info.Name)
			}
			filename = strings.ReplaceAll(filename, "/", "_")
			filename = strings.ReplaceAll(filename, "\\", "_")
			if filename == "" {
				filename = "poc"
			}
			if !strings.HasSuffix(filename, ".yaml") && !strings.HasSuffix(filename, ".yml") {
				filename += ".yaml"
			}
		}

		f, err := w.Create(filename)
		if err != nil {
			continue
		}
		_, err = f.Write([]byte(poc.RawContent))
		if err != nil {
			continue
		}
	}

	if err := w.Close(); err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to create ZIP archive", err)
		return
	}

	c.Header("Content-Disposition", "attachment; filename=pocs.zip")
	c.Header("Content-Type", "application/zip")
	c.Data(http.StatusOK, "application/zip", buf.Bytes())
}

func (h *ImportHandler) ExportPOCsLegacyGet(c *gin.Context) {
	response.ErrorResponse(c, http.StatusMethodNotAllowed, "Use POST /api/v1/pocs/export", nil)
}

func parseExportPOCsRequest(c *gin.Context) (*ExportPOCsRequest, error) {
	req := &ExportPOCsRequest{
		IDs:        splitCommaList(c.Query("ids")),
		Keyword:    c.Query("keyword"),
		Content:    c.Query("content"),
		Category:   c.Query("category"),
		Tags:       splitCommaList(c.Query("tags")),
		Severities: splitCommaList(append(c.QueryArray("severity"), c.Query("severity"))...),
		Source:     c.Query("source"),
		StartDate:  c.Query("start_date"),
		EndDate:    c.Query("end_date"),
		SortField:  c.Query("sort_field"),
		SortOrder:  c.Query("sort_order"),
	}

	var body ExportPOCsRequest
	if err := c.ShouldBindJSON(&body); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}

	if len(body.IDs) > 0 {
		req.IDs = body.IDs
	}
	if body.Keyword != "" {
		req.Keyword = body.Keyword
	}
	if body.Content != "" {
		req.Content = body.Content
	}
	if body.Category != "" {
		req.Category = body.Category
	}
	if len(body.Tags) > 0 {
		req.Tags = body.Tags
	}
	if body.Severity != "" {
		req.Severities = splitCommaList(body.Severity)
	}
	if len(body.Severities) > 0 {
		req.Severities = body.Severities
	}
	if body.Source != "" {
		req.Source = body.Source
	}
	if body.StartDate != "" {
		req.StartDate = body.StartDate
	}
	if body.EndDate != "" {
		req.EndDate = body.EndDate
	}
	if body.SortField != "" {
		req.SortField = body.SortField
	}
	if body.SortOrder != "" {
		req.SortOrder = body.SortOrder
	}

	req.IDs = normalizeAndDeduplicateIDs(req.IDs)
	req.Tags = splitCommaList(req.Tags...)
	req.Severities = splitCommaList(req.Severities...)
	return req, nil
}

func normalizeAndDeduplicateIDs(ids []string) []string {
	if len(ids) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(ids))
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		for _, item := range splitCommaList(id) {
			if _, ok := seen[item]; ok {
				continue
			}
			seen[item] = struct{}{}
			result = append(result, item)
		}
	}
	return result
}

func (h *ImportHandler) ImportFingerprints(c *gin.Context) {
	content, err := h.readFileContent(c)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	importedCount := 0
	duplicateCount := 0

	type ImportError struct {
		Name  string `json:"name"`
		Error string `json:"error"`
	}
	var failures []ImportError

	type fpPayload struct {
		Name string
		DSL  []string
		Tags []string
		Path []string
	}
	var payloads []fpPayload

	// 1. Try parsing as dictionary format (name: {dsl: [...]})
	// This covers the format used in resources/fingerprint/
	fpsDict := make(map[string]struct {
		DSL  model.FlexibleStringSlice `yaml:"dsl"`
		Tags model.FlexibleStringSlice `yaml:"tags"`
		Path model.FlexibleStringSlice `yaml:"path"`
	})
	// yaml.Unmarshal can handle JSON too
	if err := yaml.Unmarshal(content, &fpsDict); err == nil && len(fpsDict) > 0 {
		for name, fp := range fpsDict {
			payloads = append(payloads, fpPayload{
				Name: name,
				DSL:  []string(fp.DSL),
				Tags: []string(fp.Tags),
				Path: []string(fp.Path),
			})
		}
	} else {
		// 2. Fallback to array format ([{name:..., dsl:...}])
		var fps []struct {
			Name string                    `json:"name" yaml:"name"`
			DSL  model.FlexibleStringSlice `json:"dsl" yaml:"dsl"`
			Tags model.FlexibleStringSlice `json:"tags" yaml:"tags"`
			Path model.FlexibleStringSlice `json:"path" yaml:"path"`
		}

		if err := yaml.Unmarshal(content, &fps); err != nil {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid file format (YAML/JSON dict or list required)", err)
			return
		}

		for _, fp := range fps {
			payloads = append(payloads, fpPayload{
				Name: fp.Name,
				DSL:  []string(fp.DSL),
				Tags: []string(fp.Tags),
				Path: []string(fp.Path),
			})
		}
	}

	for _, item := range payloads {
		_, err := h.fpService.CreateFingerprint(c.Request.Context(), item.Name, item.DSL, item.Tags, item.Path)
		if err != nil {
			if isDuplicateKeyError(err) {
				duplicateCount++
				continue
			}
			failures = append(failures, ImportError{Name: item.Name, Error: err.Error()})
			continue
		}
		importedCount++
	}

	msg := buildImportSummaryMsg(importedCount, len(failures), duplicateCount)
	c.JSON(http.StatusOK, response.Response{
		Code: 200,
		Msg:  msg,
		Data: gin.H{
			"imported_count": importedCount,
			"imported":       importedCount,
			"failed":         len(failures),
			"duplicates":     duplicateCount,
			"errors":         failures,
		},
	})
}

func (h *ImportHandler) ExportFingerprints(c *gin.Context) {
	keyword := c.Query("keyword")

	const pageSize int64 = 1000
	var (
		page int64 = 1
		fps  []*model.Fingerprint
	)

	for {
		batch, total, err := h.fpService.ListFingerprints(c.Request.Context(), page, pageSize, keyword)
		if err != nil {
			response.ErrorResponse(c, http.StatusInternalServerError, "Failed to export Fingerprints", err)
			return
		}

		fps = append(fps, batch...)
		if len(batch) == 0 || int64(len(fps)) >= total {
			break
		}
		page++
	}

	data, err := buildFingerprintExportYAML(fps)
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to marshal Fingerprints as YAML", err)
		return
	}

	contentType := "application/x-yaml; charset=utf-8"
	c.Header("Content-Disposition", "attachment; filename=\"fingerprints.yaml\"; filename*=UTF-8''fingerprints.yaml")
	c.Header("Content-Type", contentType)
	c.Data(http.StatusOK, contentType, data)
}

func buildFingerprintExportYAML(fps []*model.Fingerprint) ([]byte, error) {
	sorted := make([]*model.Fingerprint, 0, len(fps))
	for _, fp := range fps {
		if fp == nil || strings.TrimSpace(fp.Name) == "" {
			continue
		}
		sorted = append(sorted, fp)
	}

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Name < sorted[j].Name
	})

	root := &yaml.Node{Kind: yaml.MappingNode}
	for _, fp := range sorted {
		valueNode := &yaml.Node{Kind: yaml.MappingNode}

		tags := strings.Join(splitCommaList(fp.Tags...), ",")
		valueNode.Content = append(valueNode.Content, yamlStringNode("tags"), yamlStringNode(tags))

		if len(fp.Path) > 0 {
			valueNode.Content = append(valueNode.Content, yamlStringNode("path"), yamlDoubleQuotedSeqNode(fp.Path))
		}

		valueNode.Content = append(valueNode.Content, yamlStringNode("dsl"), yamlDoubleQuotedSeqNode(fp.DSL))
		root.Content = append(root.Content, yamlStringNode(fp.Name), valueNode)
	}

	return yaml.Marshal(root)
}

func yamlStringNode(value string) *yaml.Node {
	return &yaml.Node{
		Kind:  yaml.ScalarNode,
		Tag:   "!!str",
		Value: value,
	}
}

func yamlDoubleQuotedSeqNode(values []string) *yaml.Node {
	seq := &yaml.Node{
		Kind: yaml.SequenceNode,
		Tag:  "!!seq",
	}

	for _, v := range values {
		seq.Content = append(seq.Content, &yaml.Node{
			Kind:  yaml.ScalarNode,
			Tag:   "!!str",
			Style: yaml.DoubleQuotedStyle,
			Value: v,
		})
	}
	return seq
}

func (h *ImportHandler) ImportDictionaries(c *gin.Context) {
	content, err := h.readFileContent(c)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	lines := strings.Split(string(content), "\n")
	var validLines []string
	for _, l := range lines {
		if t := strings.TrimSpace(l); t != "" {
			validLines = append(validLines, t)
		}
	}

	name := c.PostForm("name")
	dtype := c.PostForm("type")
	category := c.PostForm("category")
	desc := c.PostForm("description")

	if name == "" {
		name = "Imported Dictionary"
	}
	if category == "" {
		category = dtype
	}
	if category == "" {
		category = "general"
	}

	dict, err := h.dictService.CreateDictionary(c.Request.Context(), name, category, desc, validLines, string(content))
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to import dictionary", err)
		return
	}

	response.CreatedResponse(c, dict)
}

func (h *ImportHandler) ExportDictionaries(c *gin.Context) {
	keyword := c.Query("keyword")
	category := c.Query("category")

	const pageSize int64 = 1000
	var (
		page  int64 = 1
		dicts []*model.Dictionary
	)

	for {
		batch, err := h.dictService.ListDictionaries(c.Request.Context(), page, pageSize, keyword, category)
		if err != nil {
			response.ErrorResponse(c, http.StatusInternalServerError, "Failed to export Dictionaries", err)
			return
		}

		dicts = append(dicts, batch...)
		if len(batch) < int(pageSize) {
			break
		}
		page++
	}

	c.Header("Content-Disposition", "attachment; filename=dictionaries.json")
	c.Header("Content-Type", "application/json")
	json.NewEncoder(c.Writer).Encode(dicts)
}
