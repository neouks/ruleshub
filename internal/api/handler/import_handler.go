package handler

import (
	"archive/zip"
	"bytes"
	"context"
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
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"gopkg.in/yaml.v3"
)

type ImportHandler struct {
	pocService  *service.POCService
	fpService   *service.FingerprintService
	dictService *service.DictionaryService
	pocImportMu sync.RWMutex
	pocImport   *POCImportJob
	pocCancel   context.CancelFunc
}

const (
	maxFingerprintImportFileSize int64 = 8 << 20   // 8 MiB
	maxDictionaryImportFileSize  int64 = 16 << 20  // 16 MiB
	maxPOCZipUploadSize          int64 = 128 << 20 // 128 MiB
	maxPOCZipEntrySize           int64 = 2 << 20   // 2 MiB
	maxPOCZipTotalUncompressed   int64 = 256 << 20 // 256 MiB
	maxPOCZipEntries                   = 20000
)

const (
	pocImportJobIdle                = "idle"
	pocImportJobRunning             = "running"
	pocImportJobCompleted           = "completed"
	pocImportJobCompletedWithErrors = "completed_with_errors"
	pocImportJobCancelled           = "cancelled"
)

type POCImportMode string

const (
	pocImportModeAuto   POCImportMode = "auto"
	pocImportModeSingle POCImportMode = "single"
	pocImportModeMulti  POCImportMode = "multi"
	pocImportModeZip    POCImportMode = "zip"
)

type POCImportItem struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

type POCImportJob struct {
	ID          string          `json:"id"`
	Status      string          `json:"status"`
	Source      string          `json:"source"`
	Mode        string          `json:"mode"`
	Total       int             `json:"total"`
	Processed   int             `json:"processed"`
	Imported    int             `json:"imported"`
	Failed      int             `json:"failed"`
	Duplicates  int             `json:"duplicates"`
	Items       []POCImportItem `json:"items,omitempty"`
	StartedAt   time.Time       `json:"started_at"`
	FinishedAt  time.Time       `json:"finished_at,omitempty"`
	Error       string          `json:"error,omitempty"`
}

type pocImportCandidate struct {
	Name     string
	FilePath string
	Content  string
}

type pocImportParseResult struct {
	Mode  POCImportMode
	Items []pocImportCandidate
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

func (h *ImportHandler) readFileContent(c *gin.Context, maxSize int64) ([]byte, error) {
	file, err := c.FormFile("file")
	if err != nil {
		return nil, fmt.Errorf("file upload failed: %w", err)
	}
	if file.Size > 0 && file.Size > maxSize {
		return nil, fmt.Errorf("file too large: %d bytes (limit %d bytes)", file.Size, maxSize)
	}

	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	content, err := readAllWithLimit(src, maxSize)
	if err != nil {
		return nil, err
	}
	return content, nil
}

func readAllWithLimit(r io.Reader, limit int64) ([]byte, error) {
	limited := &io.LimitedReader{R: r, N: limit + 1}
	content, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if int64(len(content)) > limit {
		return nil, fmt.Errorf("file exceeds limit %d bytes", limit)
	}
	return content, nil
}

func openPOCZipReader(c *gin.Context) (*zip.Reader, io.Closer, error) {
	file, err := c.FormFile("file")
	if err != nil {
		return nil, nil, fmt.Errorf("file upload failed: %w", err)
	}
	if file.Size <= 0 {
		return nil, nil, errors.New("invalid file size")
	}
	if file.Size > maxPOCZipUploadSize {
		return nil, nil, fmt.Errorf("ZIP file too large: %d bytes (limit %d bytes)", file.Size, maxPOCZipUploadSize)
	}

	src, err := file.Open()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open file: %w", err)
	}

	zipReader, err := zip.NewReader(src, file.Size)
	if err != nil {
		_ = src.Close()
		return nil, nil, err
	}
	return zipReader, src, nil
}

func clonePOCImportJob(job *POCImportJob) *POCImportJob {
	if job == nil {
		return nil
	}
	cloned := *job
	if len(job.Items) > 0 {
		cloned.Items = append([]POCImportItem(nil), job.Items...)
	}
	return &cloned
}

func (h *ImportHandler) getPOCImportStatus() *POCImportJob {
	h.pocImportMu.RLock()
	defer h.pocImportMu.RUnlock()
	if h.pocImport == nil {
		return &POCImportJob{Status: pocImportJobIdle}
	}
	return clonePOCImportJob(h.pocImport)
}

func (h *ImportHandler) setPOCImportJob(job *POCImportJob, cancel context.CancelFunc) {
	h.pocImportMu.Lock()
	defer h.pocImportMu.Unlock()
	h.pocImport = clonePOCImportJob(job)
	h.pocCancel = cancel
}

func (h *ImportHandler) updatePOCImportJob(update func(job *POCImportJob)) {
	h.pocImportMu.Lock()
	defer h.pocImportMu.Unlock()
	if h.pocImport == nil {
		return
	}
	update(h.pocImport)
}

func (h *ImportHandler) parsePOCImportRequest(c *gin.Context) (*pocImportParseResult, string, error) {
	file, err := c.FormFile("file")
	if err != nil {
		return nil, "", fmt.Errorf("file upload failed: %w", err)
	}
	source := strings.TrimSpace(c.PostForm("source"))
	if source == "" {
		source = "import_upload"
	}

	mode := POCImportMode(strings.ToLower(strings.TrimSpace(c.PostForm("mode"))))
	if mode == "" {
		mode = pocImportModeAuto
	}

	filename := strings.ToLower(file.Filename)
	switch mode {
	case pocImportModeZip:
		return h.parsePOCZipImport(c, source)
	case pocImportModeSingle, pocImportModeMulti:
		return h.parsePOCTextImport(c, source, mode)
	case pocImportModeAuto:
		if strings.HasSuffix(filename, ".zip") {
			return h.parsePOCZipImport(c, source)
		}
		return h.parsePOCTextImport(c, source, mode)
	default:
		return nil, source, fmt.Errorf("unsupported import mode: %s", mode)
	}
}

func (h *ImportHandler) parsePOCZipImport(c *gin.Context, source string) (*pocImportParseResult, string, error) {
	zipReader, closer, err := openPOCZipReader(c)
	if err != nil {
		return nil, source, err
	}
	defer closer.Close()
	if len(zipReader.File) > maxPOCZipEntries {
		return nil, source, fmt.Errorf("entries=%d, limit=%d", len(zipReader.File), maxPOCZipEntries)
	}

	items := make([]pocImportCandidate, 0)
	var totalUncompressed int64
	for _, file := range zipReader.File {
		if file.FileInfo().IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(file.Name))
		if ext != ".yaml" && ext != ".yml" {
			continue
		}
		if file.UncompressedSize64 > uint64(maxPOCZipEntrySize) {
			continue
		}
		totalUncompressed += int64(file.UncompressedSize64)
		if totalUncompressed > maxPOCZipTotalUncompressed {
			return nil, source, fmt.Errorf("uncompressed size exceeds %d bytes", maxPOCZipTotalUncompressed)
		}

		f, err := file.Open()
		if err != nil {
			continue
		}
		fileContent, err := readAllWithLimit(f, maxPOCZipEntrySize)
		_ = f.Close()
		if err != nil {
			continue
		}

		items = append(items, pocImportCandidate{
			Name:     filepath.Base(file.Name),
			FilePath: filepath.ToSlash(strings.TrimSpace(file.Name)),
			Content:  string(fileContent),
		})
	}
	if len(items) == 0 {
		return nil, source, errors.New("未识别到可导入的 ZIP POC 文件")
	}
	return &pocImportParseResult{Mode: pocImportModeZip, Items: items}, source, nil
}

func (h *ImportHandler) parsePOCTextImport(c *gin.Context, source string, requestedMode POCImportMode) (*pocImportParseResult, string, error) {
	file, err := c.FormFile("file")
	if err != nil {
		return nil, source, fmt.Errorf("file upload failed: %w", err)
	}
	content, err := h.readFileContent(c, maxDictionaryImportFileSize)
	if err != nil {
		return nil, source, err
	}

	filename := strings.TrimSpace(file.Filename)
	parts := splitPOCImportDocuments(string(content))
	if len(parts) == 0 {
		return nil, source, errors.New("未识别到可导入的 POC 内容")
	}

	mode := requestedMode
	if mode == pocImportModeAuto {
		if len(parts) > 1 {
			mode = pocImportModeMulti
		} else {
			mode = pocImportModeSingle
		}
	}

	items := make([]pocImportCandidate, 0, len(parts))
	for index, part := range parts {
		name := filename
		if len(parts) > 1 {
			ext := filepath.Ext(filename)
			base := strings.TrimSuffix(filename, ext)
			if ext == "" {
				ext = ".yaml"
			}
			name = fmt.Sprintf("%s-%02d%s", base, index+1, ext)
		}
		items = append(items, pocImportCandidate{
			Name:     name,
			FilePath: name,
			Content:  part,
		})
	}
	return &pocImportParseResult{Mode: mode, Items: items}, source, nil
}

func splitPOCImportDocuments(content string) []string {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	trimmed := strings.TrimSpace(normalized)
	if trimmed == "" {
		return nil
	}

	blocks := strings.Split(trimmed, "\n---")
	items := make([]string, 0, len(blocks))
	for _, block := range blocks {
		doc := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(block), "---"))
		if doc == "" {
			continue
		}
		items = append(items, doc)
	}
	return items
}

func (h *ImportHandler) runPOCImportJob(ctx context.Context, jobID string, source string, mode POCImportMode, items []pocImportCandidate) {
	for index, item := range items {
		select {
		case <-ctx.Done():
			h.pocImportMu.Lock()
			if h.pocImport != nil {
				h.pocImport.Status = pocImportJobCancelled
				h.pocImport.FinishedAt = time.Now().UTC()
			}
			h.pocCancel = nil
			h.pocImportMu.Unlock()
			return
		default:
		}

		h.updatePOCImportJob(func(current *POCImportJob) {
			if index < len(current.Items) {
				current.Items[index].Status = "running"
			}
		})

		_, err := h.pocService.CreatePOC(ctx, item.Content, source, item.FilePath)
		h.updatePOCImportJob(func(current *POCImportJob) {
			current.Processed++
			if index < len(current.Items) {
				current.Items[index].Error = ""
			}
			switch {
			case err == nil:
				current.Imported++
				if index < len(current.Items) {
					current.Items[index].Status = "success"
				}
			case isDuplicateKeyError(err):
				current.Duplicates++
				if index < len(current.Items) {
					current.Items[index].Status = "duplicate"
				}
			default:
				current.Failed++
				if index < len(current.Items) {
					current.Items[index].Status = "failed"
					current.Items[index].Error = err.Error()
				}
			}
		})
	}

	h.updatePOCImportJob(func(current *POCImportJob) {
		current.FinishedAt = time.Now().UTC()
		if current.Failed > 0 {
			current.Status = pocImportJobCompletedWithErrors
			return
		}
		current.Status = pocImportJobCompleted
	})
	h.pocImportMu.Lock()
	h.pocCancel = nil
	h.pocImportMu.Unlock()
}

func buildPOCImportJob(jobID string, source string, mode POCImportMode, items []pocImportCandidate) *POCImportJob {
	job := &POCImportJob{
		ID:        jobID,
		Status:    pocImportJobRunning,
		Source:    source,
		Mode:      string(mode),
		Total:     len(items),
		Items:     make([]POCImportItem, 0, len(items)),
		StartedAt: time.Now().UTC(),
	}
	for _, item := range items {
		job.Items = append(job.Items, POCImportItem{Name: item.Name, Status: "pending"})
	}
	return job
}

func (h *ImportHandler) ImportPOCs(c *gin.Context) {
	h.pocImportMu.Lock()
	if h.pocImport != nil && h.pocImport.Status == pocImportJobRunning {
		h.pocImportMu.Unlock()
		response.ErrorResponse(c, http.StatusConflict, "POC import task is already running", errors.New("poc import task is already running"))
		return
	}
	h.pocImportMu.Unlock()

	parsed, source, err := h.parsePOCImportRequest(c)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid POC import request", err)
		return
	}

	jobID := fmt.Sprintf("poc-import-%d", time.Now().UnixNano())
	jobCtx, cancel := context.WithCancel(context.Background())
	job := buildPOCImportJob(jobID, source, parsed.Mode, parsed.Items)
	h.setPOCImportJob(job, cancel)
	go h.runPOCImportJob(jobCtx, jobID, source, parsed.Mode, parsed.Items)
	response.SuccessResponse(c, job)
}

func (h *ImportHandler) GetPOCImportStatus(c *gin.Context) {
	response.SuccessResponse(c, h.getPOCImportStatus())
}

func (h *ImportHandler) CancelPOCImport(c *gin.Context) {
	h.pocImportMu.Lock()
	defer h.pocImportMu.Unlock()
	if h.pocCancel != nil {
		h.pocCancel()
		h.pocCancel = nil
	}
	if h.pocImport == nil {
		response.SuccessResponse(c, &POCImportJob{Status: pocImportJobIdle})
		return
	}
	response.SuccessResponse(c, clonePOCImportJob(h.pocImport))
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
				startDate,
				endDate,
				sortField,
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
	content, err := h.readFileContent(c, maxFingerprintImportFileSize)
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
		Name      string
		DSL       []string
		Tags      []string
		Path      []string
		Condition string
	}
	var payloads []fpPayload

	// 1. Try parsing as dictionary format (name: {dsl: [...]})
	// This covers the format used in resources/fingerprint/
	fpsDict := make(map[string]struct {
		DSL       model.FlexibleStringSlice `yaml:"dsl"`
		Tags      model.FlexibleStringSlice `yaml:"tags"`
		Path      model.FlexibleStringSlice `yaml:"path"`
		Condition string                    `yaml:"condition"`
	})
	// yaml.Unmarshal can handle JSON too
	if err := yaml.Unmarshal(content, &fpsDict); err == nil && len(fpsDict) > 0 {
		for name, fp := range fpsDict {
			payloads = append(payloads, fpPayload{
				Name:      name,
				DSL:       []string(fp.DSL),
				Tags:      []string(fp.Tags),
				Path:      []string(fp.Path),
				Condition: fp.Condition,
			})
		}
	} else {
		// 2. Fallback to array format ([{name:..., dsl:...}])
		var fps []struct {
			Name      string                    `json:"name" yaml:"name"`
			DSL       model.FlexibleStringSlice `json:"dsl" yaml:"dsl"`
			Tags      model.FlexibleStringSlice `json:"tags" yaml:"tags"`
			Path      model.FlexibleStringSlice `json:"path" yaml:"path"`
			Condition string                    `json:"condition" yaml:"condition"`
		}

		if err := yaml.Unmarshal(content, &fps); err != nil {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid file format (YAML/JSON dict or list required)", err)
			return
		}

		for _, fp := range fps {
			payloads = append(payloads, fpPayload{
				Name:      fp.Name,
				DSL:       []string(fp.DSL),
				Tags:      []string(fp.Tags),
				Path:      []string(fp.Path),
				Condition: fp.Condition,
			})
		}
	}

	for _, item := range payloads {
		_, err := h.fpService.CreateFingerprint(c.Request.Context(), item.Name, item.DSL, item.Tags, item.Path, item.Condition)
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
		batch, total, err := h.fpService.ListFingerprints(c.Request.Context(), page, pageSize, keyword, "updated_at", -1)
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
		if cond := strings.ToLower(strings.TrimSpace(fp.Condition)); cond == "and" {
			valueNode.Content = append(valueNode.Content, yamlStringNode("condition"), yamlStringNode("and"))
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
	content, err := h.readFileContent(c, maxDictionaryImportFileSize)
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
		if errors.Is(err, service.ErrInvalidDictionaryCategory) || errors.Is(err, service.ErrInvalidDictionaryContent) {
			response.ErrorResponse(c, http.StatusBadRequest, "Invalid dictionary import payload", err)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to import dictionary", err)
		return
	}

	response.CreatedResponse(c, dict)
}

func (h *ImportHandler) ExportDictionaries(c *gin.Context) {
	name := strings.TrimSpace(c.Query("name"))
	if name == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "Dictionary name is required", errors.New("empty dictionary name"))
		return
	}

	dict, err := h.dictService.GetDictionaryByNameRaw(c.Request.Context(), name)
	if err != nil {
		if response.IsNotFound(err) {
			response.ErrorResponse(c, http.StatusNotFound, "Dictionary not found", nil)
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to export dictionary", err)
		return
	}

	filename := buildDictionaryExportFilename(name)
	contentType := "text/plain; charset=utf-8"
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"; filename*=UTF-8''%s", filename, filename))
	c.Header("Content-Type", contentType)
	c.Data(http.StatusOK, contentType, []byte(buildDictionaryExportText(dict)))
}

func buildDictionaryExportFilename(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "dictionary.txt"
	}

	var b strings.Builder
	b.Grow(len(name))
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}

	base := strings.Trim(strings.TrimSpace(b.String()), "_.")
	if base == "" {
		base = "dictionary"
	}
	if !strings.HasSuffix(strings.ToLower(base), ".txt") {
		base += ".txt"
	}
	return base
}

func buildDictionaryExportText(dict *model.Dictionary) string {
	if dict == nil {
		return ""
	}

	if dict.ContentText != "" {
		return dict.ContentText
	}
	if len(dict.Content) == 0 {
		return ""
	}
	return strings.Join(dict.Content, "\n")
}
