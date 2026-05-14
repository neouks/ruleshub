package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"go.mongodb.org/mongo-driver/mongo"
	"ruleshub/internal/engine"
	"ruleshub/internal/model"
	"ruleshub/internal/repository"
)

type POCService struct {
	repo         *repository.POCRepository
	categoryRepo *repository.POCCategoryRepository
	shareRepo    *repository.POCShareRepository
	scanner      engine.POCScanner
	nucleiUpdate *NucleiTemplateUpdateJob
	nucleiCheck  *nucleiTemplateUpdateSnapshot
	nucleiIndex  map[string]int
	nucleiCancel context.CancelFunc
	nucleiMu     sync.RWMutex
}

type NucleiTemplateUpdateResult struct {
	RemoteCount int  `json:"remote_count"`
	LocalCount  int  `json:"local_count"`
	NewCount    int  `json:"new_count"`
	Pulled      int  `json:"pulled"`
	Created     int  `json:"created"`
	Updated     int  `json:"updated"`
	Deleted     int  `json:"deleted"`
	Skipped     int  `json:"skipped"`
	Failed      int  `json:"failed"`
	Unchanged   bool `json:"unchanged"`
	Severities  []string `json:"severities,omitempty"`
}

type NucleiTemplateUpdateCheckResult struct {
	RemoteCount int                        `json:"remote_count"`
	LocalCount  int                        `json:"local_count"`
	NewCount    int                        `json:"new_count"`
	Unchanged   bool                       `json:"unchanged"`
	Items       []NucleiTemplateUpdateItem `json:"items,omitempty"`
	Severities  []string                   `json:"severities,omitempty"`
}

type NucleiTemplateUpdateItem struct {
	FilePath string `json:"file_path"`
	Name     string `json:"name"`
	Status   string `json:"status"`
	Error    string `json:"error,omitempty"`
}

type NucleiTemplateUpdateJob struct {
	ID          string                     `json:"id"`
	Status      string                     `json:"status"`
	RemoteCount int                        `json:"remote_count"`
	LocalCount  int                        `json:"local_count"`
	NewCount    int                        `json:"new_count"`
	Pulled      int                        `json:"pulled"`
	Created     int                        `json:"created"`
	Updated     int                        `json:"updated"`
	Skipped     int                        `json:"skipped"`
	Failed      int                        `json:"failed"`
	Items       []NucleiTemplateUpdateItem `json:"items,omitempty"`
	Severities  []string                   `json:"severities,omitempty"`
	Error       string                     `json:"error,omitempty"`
	StartedAt   time.Time                  `json:"started_at"`
	FinishedAt  time.Time                  `json:"finished_at,omitempty"`
}

type nucleiTemplateUpdateSnapshot struct {
	RemoteCount int
	LocalCount  int
	NewFiles    []string
	PreparedAt  time.Time
}

type nucleiTemplatePullStats struct {
	Created int
	Updated int
	Skipped int
	Failed  int
}

type nucleiTemplatePullProgress struct {
	FilePath string
	Name     string
	Status   string
	Created  bool
	Err      error
}

type nucleiTemplateUpsertResult struct {
	Created bool
	Skipped bool
	Name    string
}

var ErrInvalidPOCCategory = errors.New("invalid POC category path")
var ErrPOCCategoryNotFound = errors.New("POC category not found")
var ErrPOCCategoryAlreadyExists = errors.New("POC category already exists")
var ErrNucleiTemplateUpdateRunning = errors.New("nuclei template update is already running")
var ErrInvalidNucleiTemplateSeverity = errors.New("invalid nuclei template severity selection")
var ErrInvalidPOCShareToken = errors.New("invalid POC share token")
var ErrExpiredPOCShareToken = errors.New("POC share link expired")
var ErrInvalidPOCShareExpireHours = errors.New("invalid POC share expire hours")

const (
	defaultPOCShareExpireHours = 6
	nucleiTemplatesSource      = "nuclei-templates"
	nucleiTemplatesHTTPPrefix  = "http/"
	nucleiGitHubTreeBaseURL    = "https://api.github.com/repos/projectdiscovery/nuclei-templates/git/trees/"
	nucleiGitHubRootTreeURL    = nucleiGitHubTreeBaseURL + "main"
	nucleiGitHubRawBaseURL     = "https://raw.githubusercontent.com/projectdiscovery/nuclei-templates/main/"
	nucleiTemplateSyncWorkers  = 8
	nucleiTemplateCheckTTL     = 45 * time.Second
)

var defaultNucleiTemplateSyncSeverities = []string{"critical", "high", "medium", "low"}

var supportedNucleiTemplateSyncSeverities = map[string]struct{}{
	"critical": {},
	"high":     {},
	"medium":   {},
	"low":      {},
	"info":     {},
	"unknown":  {},
}

const (
	nucleiTemplateJobIdle                = "idle"
	nucleiTemplateJobRunning             = "running"
	nucleiTemplateJobCanceling           = "canceling"
	nucleiTemplateJobCancelled           = "cancelled"
	nucleiTemplateJobCompleted           = "completed"
	nucleiTemplateJobCompletedWithErrors = "completed_with_errors"
)

const (
	nucleiTemplateItemPending   = "pending"
	nucleiTemplateItemRunning   = "running"
	nucleiTemplateItemSuccess   = "success"
	nucleiTemplateItemSkipped   = "skipped"
	nucleiTemplateItemFailed    = "failed"
	nucleiTemplateItemCancelled = "cancelled"
)

func NewPOCService(repo *repository.POCRepository, categoryRepo *repository.POCCategoryRepository, shareRepo *repository.POCShareRepository, scanner engine.POCScanner) *POCService {
	return &POCService{
		repo:         repo,
		categoryRepo: categoryRepo,
		shareRepo:    shareRepo,
		scanner:      scanner,
	}
}

func (s *POCService) CreatePOC(ctx context.Context, content string, source string, filePath string) (*model.POC, error) {
	// ValidateAndParse combines validation with parsing to avoid duplicate YAML unmarshaling
	template, err := s.scanner.ValidateAndParse(content)
	if err != nil {
		slog.ErrorContext(ctx, "POC validation failed", slog.String("error", err.Error()))
		return nil, err
	}

	normalizedFilePath := normalizePOCFilePath(filePath, template.Id)
	if strings.TrimSpace(filePath) != "" && normalizedFilePath == "" {
		return nil, ErrInvalidPOCCategory
	}
	categoryPath := normalizePOCCategoryPath(normalizedFilePath)
	if categoryPath != "" {
		if err := s.ensurePOCCategory(ctx, categoryPath); err != nil {
			slog.ErrorContext(ctx, "POC category sync failed",
				slog.String("category", categoryPath),
				slog.String("error", err.Error()))
			return nil, err
		}
	}

	poc := &model.POC{
		TemplateID: template.Id,
		Info: model.POCInfo{
			Name:        template.Info.Name,
			Author:      template.Info.Author,
			Severity:    template.Info.Severity,
			Description: template.Info.Description,
			Tags:        []string(template.Info.Tags),
			Reference:   []string(template.Info.Reference),
		},
		RawContent: content,
		Source:     source,
		FilePath:   normalizedFilePath,
	}

	if err := s.repo.Create(ctx, poc); err != nil {
		slog.ErrorContext(ctx, "POC persistence failed",
			slog.String("template_id", template.Id),
			slog.String("error", err.Error()))
		return nil, err
	}

	slog.InfoContext(ctx, "POC created successfully",
		slog.String("template_id", template.Id),
		slog.String("name", template.Info.Name),
		slog.String("severity", template.Info.Severity))
	return poc, nil
}

func (s *POCService) upsertPOC(ctx context.Context, content string, source string, filePath string) (bool, error) {
	template, err := s.scanner.ValidateAndParse(content)
	if err != nil {
		return false, err
	}

	return s.upsertPOCFromTemplate(ctx, template, content, source, filePath)
}

func (s *POCService) upsertNucleiTemplatePOC(ctx context.Context, content string, filePath string, allowedSeverities map[string]struct{}) (nucleiTemplateUpsertResult, error) {
	template, err := s.scanner.ValidateAndParse(content)
	if err != nil {
		return nucleiTemplateUpsertResult{}, err
	}
	result := nucleiTemplateUpsertResult{
		Name: normalizeNucleiTemplateDisplayName(template.Info.Name, filePath),
	}
	if !isAllowedNucleiTemplateSeverity(template.Info.Severity, allowedSeverities) {
		result.Skipped = true
		return result, nil
	}

	created, err := s.upsertPOCFromTemplate(ctx, template, content, nucleiTemplatesSource, filePath)
	result.Created = created
	return result, err
}

func (s *POCService) upsertPOCFromTemplate(ctx context.Context, template *engine.POCTemplate, content string, source string, filePath string) (bool, error) {
	normalizedFilePath := normalizePOCFilePath(filePath, template.Id)
	if strings.TrimSpace(filePath) != "" && normalizedFilePath == "" {
		return false, ErrInvalidPOCCategory
	}
	categoryPath := normalizePOCCategoryPath(normalizedFilePath)
	if categoryPath != "" {
		if err := s.ensurePOCCategory(ctx, categoryPath); err != nil {
			return false, err
		}
	}

	poc := &model.POC{
		TemplateID: template.Id,
		Info: model.POCInfo{
			Name:        template.Info.Name,
			Author:      template.Info.Author,
			Severity:    template.Info.Severity,
			Description: template.Info.Description,
			Tags:        []string(template.Info.Tags),
			Reference:   []string(template.Info.Reference),
		},
		RawContent: content,
		Source:     source,
		FilePath:   normalizedFilePath,
	}
	return s.repo.UpsertByTemplateIDOrFilePath(ctx, poc)
}

func (s *POCService) UpdateNucleiTemplates(ctx context.Context, severities []string) (*NucleiTemplateUpdateResult, error) {
	selectedSeverities, err := normalizeNucleiTemplateSeverities(severities)
	if err != nil {
		return nil, err
	}

	snapshot, err := s.buildNucleiTemplateUpdateSnapshot(ctx)
	if err != nil {
		return nil, err
	}

	result := &NucleiTemplateUpdateResult{
		RemoteCount: snapshot.RemoteCount,
		LocalCount:  snapshot.LocalCount,
		NewCount:    len(snapshot.NewFiles),
		Severities:  append([]string(nil), selectedSeverities...),
	}
	if len(snapshot.NewFiles) == 0 {
		result.Unchanged = true
		return result, nil
	}

	stats := s.pullNucleiTemplateFiles(ctx, snapshot.NewFiles, selectedSeverities, nil)
	result.Created = stats.Created
	result.Updated = stats.Updated
	result.Skipped = stats.Skipped
	result.Failed = stats.Failed
	result.Pulled = stats.Created + stats.Updated
	return result, nil
}

func (s *POCService) CheckNucleiTemplatesUpdate(ctx context.Context, severities []string) (*NucleiTemplateUpdateCheckResult, error) {
	selectedSeverities, err := normalizeNucleiTemplateSeverities(severities)
	if err != nil {
		return nil, err
	}

	snapshot, err := s.buildNucleiTemplateUpdateSnapshot(ctx)
	if err != nil {
		return nil, err
	}

	return &NucleiTemplateUpdateCheckResult{
		RemoteCount: snapshot.RemoteCount,
		LocalCount:  snapshot.LocalCount,
		NewCount:    len(snapshot.NewFiles),
		Unchanged:   len(snapshot.NewFiles) == 0,
		Items:       buildNucleiTemplateUpdateItems(snapshot.NewFiles),
		Severities:  append([]string(nil), selectedSeverities...),
	}, nil
}

func (s *POCService) StartNucleiTemplatesUpdate(ctx context.Context, severities []string) (*NucleiTemplateUpdateJob, error) {
	selectedSeverities, err := normalizeNucleiTemplateSeverities(severities)
	if err != nil {
		return nil, err
	}

	snapshot, err := s.getOrRefreshNucleiTemplateUpdateSnapshot(ctx)
	if err != nil {
		return nil, err
	}

	job := &NucleiTemplateUpdateJob{
		ID:          fmt.Sprintf("nuclei-%d", time.Now().UnixNano()),
		Status:      nucleiTemplateJobRunning,
		RemoteCount: snapshot.RemoteCount,
		LocalCount:  snapshot.LocalCount,
		NewCount:    len(snapshot.NewFiles),
		Items:       buildNucleiTemplateUpdateItems(snapshot.NewFiles),
		Severities:  append([]string(nil), selectedSeverities...),
		StartedAt:   time.Now().UTC(),
	}
	if len(snapshot.NewFiles) == 0 {
		job.Status = nucleiTemplateJobCompleted
		job.FinishedAt = time.Now().UTC()
		s.setNucleiTemplateUpdateJob(job)
		return cloneNucleiTemplateUpdateJob(job), nil
	}

	jobCtx, cancel := context.WithCancel(context.Background())
	if !s.setRunningNucleiTemplateUpdateJob(job, cancel) {
		cancel()
		return nil, ErrNucleiTemplateUpdateRunning
	}

	files := append([]string(nil), snapshot.NewFiles...)
	go s.runNucleiTemplateUpdateJob(jobCtx, files, selectedSeverities)
	return cloneNucleiTemplateUpdateJob(job), nil
}

func (s *POCService) GetNucleiTemplatesUpdateStatus(ctx context.Context) (*NucleiTemplateUpdateJob, error) {
	s.nucleiMu.RLock()
	defer s.nucleiMu.RUnlock()
	if s.nucleiUpdate == nil {
		return &NucleiTemplateUpdateJob{Status: nucleiTemplateJobIdle}, nil
	}
	return cloneNucleiTemplateUpdateJob(s.nucleiUpdate), nil
}

func (s *POCService) CancelNucleiTemplatesUpdate(ctx context.Context) (*NucleiTemplateUpdateJob, error) {
	s.nucleiMu.Lock()
	defer s.nucleiMu.Unlock()
	if s.nucleiUpdate == nil {
		return &NucleiTemplateUpdateJob{Status: nucleiTemplateJobIdle}, nil
	}
	if !isActiveNucleiTemplateUpdateStatus(s.nucleiUpdate.Status) {
		return cloneNucleiTemplateUpdateJob(s.nucleiUpdate), nil
	}
	if s.nucleiCancel != nil {
		s.nucleiCancel()
	}
	s.nucleiUpdate.Status = nucleiTemplateJobCanceling
	return cloneNucleiTemplateUpdateJob(s.nucleiUpdate), nil
}

func (s *POCService) runNucleiTemplateUpdateJob(ctx context.Context, files []string, severities []string) {
	_ = s.pullNucleiTemplateFiles(ctx, files, severities, func(progress nucleiTemplatePullProgress) {
		s.nucleiMu.Lock()
		defer s.nucleiMu.Unlock()
		if s.nucleiUpdate == nil {
			return
		}
		s.applyNucleiTemplateItemProgress(progress)
	})

	s.nucleiMu.Lock()
	defer s.nucleiMu.Unlock()
	if s.nucleiUpdate == nil {
		return
	}
	s.nucleiUpdate.Status = nucleiTemplateJobCompleted
	if ctx.Err() != nil {
		s.nucleiUpdate.Status = nucleiTemplateJobCancelled
		for index := range s.nucleiUpdate.Items {
			if s.nucleiUpdate.Items[index].Status == nucleiTemplateItemPending || s.nucleiUpdate.Items[index].Status == nucleiTemplateItemRunning {
				s.nucleiUpdate.Items[index].Status = nucleiTemplateItemCancelled
			}
		}
	} else if s.nucleiUpdate.Failed > 0 {
		s.nucleiUpdate.Status = nucleiTemplateJobCompletedWithErrors
	}
	s.nucleiUpdate.FinishedAt = time.Now().UTC()
	s.nucleiIndex = nil
	s.nucleiCancel = nil
}

func (s *POCService) pullNucleiTemplateFiles(ctx context.Context, files []string, severities []string, onDone func(nucleiTemplatePullProgress)) nucleiTemplatePullStats {
	client := &http.Client{Timeout: 30 * time.Second}
	jobs := make(chan string)
	var createdCount atomic.Int64
	var updatedCount atomic.Int64
	var skippedCount atomic.Int64
	var failedCount atomic.Int64
	var wg sync.WaitGroup
	allowedSeverities := buildNucleiTemplateSeveritySet(severities)

	for i := 0; i < nucleiTemplateSyncWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				var filePath string
				var ok bool
				select {
				case <-ctx.Done():
					return
				case filePath, ok = <-jobs:
					if !ok {
						return
					}
				}
				displayName := buildNucleiTemplateDisplayName(filePath)
				if onDone != nil {
					onDone(nucleiTemplatePullProgress{
						FilePath: filePath,
						Name:     displayName,
						Status:   nucleiTemplateItemRunning,
					})
				}

				content, err := fetchNucleiTemplateContent(ctx, client, filePath)
				if err != nil {
					if ctx.Err() != nil {
						return
					}
					failedCount.Add(1)
					slog.WarnContext(ctx, "Failed to fetch nuclei template",
						slog.String("path", filePath),
						slog.String("error", err.Error()))
					if onDone != nil {
						onDone(nucleiTemplatePullProgress{
							FilePath: filePath,
							Name:     displayName,
							Status:   nucleiTemplateItemFailed,
							Err:      err,
						})
					}
					continue
				}

				result, err := s.upsertNucleiTemplatePOC(ctx, string(content), filePath, allowedSeverities)
				if err != nil {
					if ctx.Err() != nil {
						return
					}
					failedCount.Add(1)
					slog.WarnContext(ctx, "Failed to upsert nuclei template",
						slog.String("path", filePath),
						slog.String("error", err.Error()))
					if onDone != nil {
						onDone(nucleiTemplatePullProgress{
							FilePath: filePath,
							Name:     normalizeNucleiTemplateDisplayName(result.Name, filePath),
							Status:   nucleiTemplateItemFailed,
							Err:      err,
						})
					}
					continue
				}
				if result.Skipped {
					skippedCount.Add(1)
					if onDone != nil {
						onDone(nucleiTemplatePullProgress{
							FilePath: filePath,
							Name:     normalizeNucleiTemplateDisplayName(result.Name, filePath),
							Status:   nucleiTemplateItemSkipped,
						})
					}
					continue
				}
				if result.Created {
					createdCount.Add(1)
				} else {
					updatedCount.Add(1)
				}
				if onDone != nil {
					onDone(nucleiTemplatePullProgress{
						FilePath: filePath,
						Name:     normalizeNucleiTemplateDisplayName(result.Name, filePath),
						Status:   nucleiTemplateItemSuccess,
						Created:  result.Created,
					})
				}
			}
		}()
	}

	for _, filePath := range files {
		select {
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return nucleiTemplatePullStats{
				Created: int(createdCount.Load()),
				Updated: int(updatedCount.Load()),
				Skipped: int(skippedCount.Load()),
				Failed:  int(failedCount.Load()),
			}
		case jobs <- filePath:
		}
	}
	close(jobs)
	wg.Wait()
	return nucleiTemplatePullStats{
		Created: int(createdCount.Load()),
		Updated: int(updatedCount.Load()),
		Skipped: int(skippedCount.Load()),
		Failed:  int(failedCount.Load()),
	}
}

func (s *POCService) setRunningNucleiTemplateUpdateJob(job *NucleiTemplateUpdateJob, cancel context.CancelFunc) bool {
	s.nucleiMu.Lock()
	defer s.nucleiMu.Unlock()
	if s.nucleiUpdate != nil && isActiveNucleiTemplateUpdateStatus(s.nucleiUpdate.Status) {
		return false
	}
	s.nucleiUpdate = cloneNucleiTemplateUpdateJob(job)
	s.nucleiCheck = nil
	s.nucleiIndex = buildNucleiTemplateItemIndex(s.nucleiUpdate.Items)
	s.nucleiCancel = cancel
	return true
}

func (s *POCService) setNucleiTemplateUpdateJob(job *NucleiTemplateUpdateJob) {
	s.nucleiMu.Lock()
	defer s.nucleiMu.Unlock()
	s.nucleiUpdate = cloneNucleiTemplateUpdateJob(job)
	s.nucleiIndex = buildNucleiTemplateItemIndex(s.nucleiUpdate.Items)
	s.nucleiCancel = nil
}

func cloneNucleiTemplateUpdateJob(job *NucleiTemplateUpdateJob) *NucleiTemplateUpdateJob {
	if job == nil {
		return nil
	}
	cloned := *job
	if len(job.Items) > 0 {
		cloned.Items = append([]NucleiTemplateUpdateItem(nil), job.Items...)
	}
	return &cloned
}

func isActiveNucleiTemplateUpdateStatus(status string) bool {
	return status == nucleiTemplateJobRunning || status == nucleiTemplateJobCanceling
}

func normalizeNucleiTemplateSeverities(severities []string) ([]string, error) {
	if len(severities) == 0 {
		return append([]string(nil), defaultNucleiTemplateSyncSeverities...), nil
	}

	seen := make(map[string]struct{}, len(severities))
	out := make([]string, 0, len(severities))
	for _, severity := range severities {
		key := strings.ToLower(strings.TrimSpace(severity))
		if key == "" {
			continue
		}
		if _, ok := supportedNucleiTemplateSyncSeverities[key]; !ok {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, key)
	}
	if len(out) == 0 {
		return nil, ErrInvalidNucleiTemplateSeverity
	}
	return out, nil
}

func buildNucleiTemplateSeveritySet(severities []string) map[string]struct{} {
	normalized, err := normalizeNucleiTemplateSeverities(severities)
	if err != nil {
		normalized = append([]string(nil), defaultNucleiTemplateSyncSeverities...)
	}
	allowed := make(map[string]struct{}, len(normalized))
	for _, severity := range normalized {
		allowed[severity] = struct{}{}
	}
	return allowed
}

func isAllowedNucleiTemplateSeverity(severity string, allowed map[string]struct{}) bool {
	key := strings.ToLower(strings.TrimSpace(severity))
	if key == "" {
		return false
	}
	_, ok := allowed[key]
	return ok
}

func (s *POCService) buildNucleiTemplateUpdateSnapshot(ctx context.Context) (*nucleiTemplateUpdateSnapshot, error) {
	remoteFiles, err := fetchNucleiHTTPTemplateFilePaths(ctx)
	if err != nil {
		return nil, err
	}
	localFiles, err := s.repo.ListFilePathsBySourceAndFilePathPrefix(ctx, nucleiTemplatesSource, nucleiTemplatesHTTPPrefix)
	if err != nil {
		return nil, err
	}
	snapshot := &nucleiTemplateUpdateSnapshot{
		RemoteCount: len(remoteFiles),
		LocalCount:  len(localFiles),
		NewFiles:    diffMissingFilePaths(remoteFiles, localFiles),
		PreparedAt:  time.Now().UTC(),
	}
	s.cacheNucleiTemplateUpdateSnapshot(snapshot)
	return snapshot, nil
}

func (s *POCService) getOrRefreshNucleiTemplateUpdateSnapshot(ctx context.Context) (*nucleiTemplateUpdateSnapshot, error) {
	s.nucleiMu.RLock()
	cached := cloneNucleiTemplateUpdateSnapshot(s.nucleiCheck)
	s.nucleiMu.RUnlock()
	if cached != nil && time.Since(cached.PreparedAt) <= nucleiTemplateCheckTTL {
		return cached, nil
	}
	return s.buildNucleiTemplateUpdateSnapshot(ctx)
}

func (s *POCService) cacheNucleiTemplateUpdateSnapshot(snapshot *nucleiTemplateUpdateSnapshot) {
	s.nucleiMu.Lock()
	defer s.nucleiMu.Unlock()
	s.nucleiCheck = cloneNucleiTemplateUpdateSnapshot(snapshot)
}

func cloneNucleiTemplateUpdateSnapshot(snapshot *nucleiTemplateUpdateSnapshot) *nucleiTemplateUpdateSnapshot {
	if snapshot == nil {
		return nil
	}
	cloned := *snapshot
	if len(snapshot.NewFiles) > 0 {
		cloned.NewFiles = append([]string(nil), snapshot.NewFiles...)
	}
	return &cloned
}

func buildNucleiTemplateUpdateItems(files []string) []NucleiTemplateUpdateItem {
	if len(files) == 0 {
		return nil
	}
	items := make([]NucleiTemplateUpdateItem, 0, len(files))
	for _, filePath := range files {
		items = append(items, NucleiTemplateUpdateItem{
			FilePath: filePath,
			Name:     buildNucleiTemplateDisplayName(filePath),
			Status:   nucleiTemplateItemPending,
		})
	}
	return items
}

func buildNucleiTemplateItemIndex(items []NucleiTemplateUpdateItem) map[string]int {
	if len(items) == 0 {
		return nil
	}
	indexes := make(map[string]int, len(items))
	for index, item := range items {
		filePath := filepath.ToSlash(strings.TrimSpace(item.FilePath))
		if filePath == "" {
			continue
		}
		indexes[filePath] = index
	}
	return indexes
}

func buildNucleiTemplateDisplayName(filePath string) string {
	base := path.Base(filepath.ToSlash(strings.TrimSpace(filePath)))
	if base == "." || base == "/" || base == "" {
		return strings.TrimSpace(filePath)
	}
	name := strings.TrimSuffix(base, path.Ext(base))
	name = strings.TrimSpace(name)
	if name == "" {
		return base
	}
	return name
}

func normalizeNucleiTemplateDisplayName(name string, filePath string) string {
	name = strings.TrimSpace(name)
	if name != "" {
		return name
	}
	return buildNucleiTemplateDisplayName(filePath)
}

func (s *POCService) applyNucleiTemplateItemProgress(progress nucleiTemplatePullProgress) {
	if s.nucleiUpdate == nil {
		return
	}
	filePath := filepath.ToSlash(strings.TrimSpace(progress.FilePath))
	if filePath != "" && s.nucleiIndex != nil {
		if index, ok := s.nucleiIndex[filePath]; ok && index >= 0 && index < len(s.nucleiUpdate.Items) {
			item := &s.nucleiUpdate.Items[index]
			if progress.Name != "" {
				item.Name = progress.Name
			}
			item.Status = progress.Status
			if progress.Err != nil {
				item.Error = progress.Err.Error()
			} else {
				item.Error = ""
			}
		}
	}

	switch progress.Status {
	case nucleiTemplateItemSuccess:
		s.nucleiUpdate.Pulled++
		if progress.Created {
			s.nucleiUpdate.Created++
		} else {
			s.nucleiUpdate.Updated++
		}
	case nucleiTemplateItemSkipped:
		s.nucleiUpdate.Skipped++
	case nucleiTemplateItemFailed:
		s.nucleiUpdate.Failed++
	}
}

func (s *POCService) CreatePOCCategory(ctx context.Context, rawPath string) (*model.POCCategory, bool, error) {
	if s.categoryRepo == nil {
		return nil, false, fmt.Errorf("POC category repository is not initialized")
	}

	categoryPath := normalizePOCCategoryPath(rawPath)
	if categoryPath == "" {
		return nil, false, ErrInvalidPOCCategory
	}

	item, created, err := s.categoryRepo.CreateCategory(ctx, categoryPath)
	if err != nil {
		return nil, false, err
	}
	return item, created, nil
}

func (s *POCService) UpdatePOCCategory(ctx context.Context, rawOldPath, rawNewPath string) (int64, int64, error) {
	oldPath := normalizePOCCategoryPath(rawOldPath)
	newPath := normalizePOCCategoryPath(rawNewPath)
	if oldPath == "" || newPath == "" {
		return 0, 0, ErrInvalidPOCCategory
	}
	if oldPath == newPath {
		return 0, 0, nil
	}
	if s.repo == nil {
		return 0, 0, fmt.Errorf("POC repository is not initialized")
	}

	exists, err := s.categoryExists(ctx, oldPath)
	if err != nil {
		return 0, 0, err
	}
	if !exists {
		return 0, 0, ErrPOCCategoryNotFound
	}

	targetExists, err := s.categoryExists(ctx, newPath)
	if err != nil {
		return 0, 0, err
	}
	if targetExists {
		return 0, 0, ErrPOCCategoryAlreadyExists
	}

	updatedPOCs, err := s.repo.RenameCategoryPrefix(ctx, oldPath, newPath)
	if err != nil {
		return 0, 0, err
	}

	var deletedCategories int64
	if s.categoryRepo != nil {
		deletedCategories, err = s.categoryRepo.DeleteByPrefix(ctx, oldPath)
		if err != nil {
			return 0, 0, err
		}
		if err := s.categoryRepo.EnsurePath(ctx, newPath); err != nil {
			return 0, 0, err
		}
	}

	return updatedPOCs, deletedCategories, nil
}

func (s *POCService) DeletePOCCategory(ctx context.Context, rawPath string) (int64, int64, error) {
	categoryPath := normalizePOCCategoryPath(rawPath)
	if categoryPath == "" {
		return 0, 0, ErrInvalidPOCCategory
	}
	if s.repo == nil {
		return 0, 0, fmt.Errorf("POC repository is not initialized")
	}

	exists, err := s.categoryExists(ctx, categoryPath)
	if err != nil {
		return 0, 0, err
	}
	if !exists {
		return 0, 0, ErrPOCCategoryNotFound
	}

	updatedPOCs, err := s.repo.RemoveCategoryPrefix(ctx, categoryPath)
	if err != nil {
		return 0, 0, err
	}

	var deletedCategories int64
	if s.categoryRepo != nil {
		deletedCategories, err = s.categoryRepo.DeleteByPrefix(ctx, categoryPath)
		if err != nil {
			return 0, 0, err
		}
	}

	return updatedPOCs, deletedCategories, nil
}

func normalizePOCFilePath(filePath string, templateID string) string {
	raw := strings.TrimSpace(filePath)
	if raw == "" {
		return ""
	}

	cleaned := filepath.ToSlash(raw)
	cleaned = strings.TrimSpace(cleaned)
	cleaned = strings.TrimPrefix(cleaned, "/")
	cleaned = strings.TrimPrefix(cleaned, "./")
	cleaned = path.Clean(cleaned)
	if cleaned == "." || cleaned == "/" || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return ""
	}
	cleaned = strings.Trim(cleaned, "/")
	if cleaned == "" {
		return ""
	}

	lower := strings.ToLower(cleaned)
	if strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml") {
		return cleaned
	}

	filename := sanitizePOCFilename(templateID)
	if filename == "" {
		filename = "poc"
	}
	return cleaned + "/" + filename + ".yaml"
}

func normalizePOCCategoryPath(raw string) string {
	cleaned := filepath.ToSlash(strings.TrimSpace(raw))
	if cleaned == "" {
		return ""
	}
	cleaned = strings.TrimPrefix(cleaned, "/")
	cleaned = strings.TrimPrefix(cleaned, "./")
	cleaned = strings.Trim(cleaned, "/")
	cleaned = path.Clean(cleaned)
	if cleaned == "." || cleaned == "/" || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return ""
	}

	lower := strings.ToLower(cleaned)
	if strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml") {
		dir := path.Dir(cleaned)
		if dir == "." || dir == "/" {
			return ""
		}
		cleaned = strings.Trim(dir, "/")
	}
	return strings.Trim(cleaned, "/")
}

func sanitizePOCFilename(input string) string {
	input = strings.TrimSpace(input)
	if input == "" {
		return ""
	}

	var b strings.Builder
	b.Grow(len(input))
	for _, r := range input {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r), r == '-', r == '_', r == '.':
			b.WriteRune(r)
		case unicode.IsSpace(r), r == '/', r == '\\':
			b.WriteByte('_')
		default:
			b.WriteByte('_')
		}
	}

	result := strings.Trim(b.String(), "._")
	result = strings.TrimSpace(result)
	return result
}

func (s *POCService) ListPOCCategories(ctx context.Context, keyword string) ([]string, error) {
	filePaths, err := s.repo.ListFilePaths(ctx)
	if err != nil {
		return nil, err
	}
	categoriesFromPOCs := extractPOCCategories(filePaths)
	if err := s.ensurePOCCategories(ctx, categoriesFromPOCs); err != nil {
		return nil, err
	}

	categories := categoriesFromPOCs
	if s.categoryRepo != nil {
		stored, err := s.categoryRepo.ListPaths(ctx)
		if err != nil {
			return nil, err
		}
		categories = mergePOCCategories(stored, categoriesFromPOCs)
	}

	return filterPOCCategoriesByKeyword(categories, keyword), nil
}

func extractPOCCategories(filePaths []string) []string {
	seen := make(map[string]struct{}, len(filePaths))
	categories := make([]string, 0, len(filePaths))

	for _, item := range filePaths {
		cleaned := filepath.ToSlash(strings.TrimSpace(item))
		if cleaned == "" {
			continue
		}
		cleaned = strings.Trim(cleaned, "/")
		cleaned = path.Clean(cleaned)
		if cleaned == "." || cleaned == "/" || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
			continue
		}

		lower := strings.ToLower(cleaned)
		if strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml") {
			dir := path.Dir(cleaned)
			if dir == "." || dir == "/" {
				continue
			}
			cleaned = strings.Trim(dir, "/")
		}
		if cleaned == "" {
			continue
		}

		if _, ok := seen[cleaned]; ok {
			continue
		}
		seen[cleaned] = struct{}{}
		categories = append(categories, cleaned)
	}

	sort.Strings(categories)
	return categories
}

func filterPOCCategoriesByKeyword(categories []string, keyword string) []string {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return categories
	}

	lowerKeyword := strings.ToLower(keyword)
	filtered := make([]string, 0, len(categories))
	for _, category := range categories {
		if strings.Contains(strings.ToLower(category), lowerKeyword) {
			filtered = append(filtered, category)
		}
	}
	return filtered
}

func mergePOCCategories(paths ...[]string) []string {
	seen := make(map[string]struct{})
	out := make([]string, 0)

	for _, list := range paths {
		for _, item := range list {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			if _, ok := seen[item]; ok {
				continue
			}
			seen[item] = struct{}{}
			out = append(out, item)
		}
	}

	sort.Strings(out)
	return out
}

func diffMissingFilePaths(remoteFiles []string, localFiles []string) []string {
	localSet := make(map[string]struct{}, len(localFiles))
	for _, filePath := range localFiles {
		filePath = filepath.ToSlash(strings.ReplaceAll(strings.TrimSpace(filePath), `\`, "/"))
		if filePath == "" {
			continue
		}
		localSet[filePath] = struct{}{}
	}

	seen := make(map[string]struct{}, len(remoteFiles))
	missing := make([]string, 0)
	for _, filePath := range remoteFiles {
		filePath = filepath.ToSlash(strings.ReplaceAll(strings.TrimSpace(filePath), `\`, "/"))
		if filePath == "" {
			continue
		}
		if _, ok := localSet[filePath]; ok {
			continue
		}
		if _, ok := seen[filePath]; ok {
			continue
		}
		seen[filePath] = struct{}{}
		missing = append(missing, filePath)
	}

	sort.Strings(missing)
	return missing
}

type nucleiGitTreeResponse struct {
	Tree []struct {
		Path string `json:"path"`
		SHA  string `json:"sha"`
		Type string `json:"type"`
	} `json:"tree"`
	Truncated bool `json:"truncated"`
}

func fetchNucleiHTTPTemplateFilePaths(ctx context.Context) ([]string, error) {
	rootTree, err := fetchNucleiGitTree(ctx, nucleiGitHubRootTreeURL)
	if err != nil {
		return nil, err
	}

	httpTreeSHA := ""
	for _, item := range rootTree.Tree {
		if item.Type == "tree" && item.Path == "http" {
			httpTreeSHA = strings.TrimSpace(item.SHA)
			break
		}
	}
	if httpTreeSHA == "" {
		return nil, fmt.Errorf("github http tree not found")
	}

	httpTree, err := fetchNucleiGitTree(ctx, nucleiGitHubTreeBaseURL+httpTreeSHA+"?recursive=1")
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{})
	paths := make([]string, 0)
	for _, item := range httpTree.Tree {
		filePath := nucleiTemplatesHTTPPrefix + strings.Trim(strings.TrimSpace(item.Path), "/")
		if item.Type != "blob" || !isNucleiHTTPTemplatePath(filePath) {
			continue
		}
		if _, ok := seen[filePath]; ok {
			continue
		}
		seen[filePath] = struct{}{}
		paths = append(paths, filePath)
	}

	sort.Strings(paths)
	return paths, nil
}

func fetchNucleiGitTree(ctx context.Context, treeURL string) (*nucleiGitTreeResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, treeURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ruleshub-nuclei-template-sync")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("github tree request failed: %s", resp.Status)
	}

	var payload nucleiGitTreeResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	if payload.Truncated {
		return nil, fmt.Errorf("github tree response is truncated")
	}
	return &payload, nil
}

func isNucleiHTTPTemplatePath(filePath string) bool {
	filePath = filepath.ToSlash(strings.TrimSpace(filePath))
	if !strings.HasPrefix(filePath, nucleiTemplatesHTTPPrefix) {
		return false
	}
	ext := strings.ToLower(path.Ext(filePath))
	return ext == ".yaml" || ext == ".yml"
}

func fetchNucleiTemplateContent(ctx context.Context, client *http.Client, filePath string) ([]byte, error) {
	if !isNucleiHTTPTemplatePath(filePath) {
		return nil, ErrInvalidPOCCategory
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, nucleiGitHubRawBaseURL+filePath, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ruleshub-nuclei-template-sync")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("github raw request failed: %s", resp.Status)
	}

	const maxTemplateSize int64 = 2 << 20
	limited := &io.LimitedReader{R: resp.Body, N: maxTemplateSize + 1}
	content, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if int64(len(content)) > maxTemplateSize {
		return nil, fmt.Errorf("template too large: %s", filePath)
	}
	return content, nil
}

func (s *POCService) ensurePOCCategory(ctx context.Context, categoryPath string) error {
	if s.categoryRepo == nil {
		return nil
	}
	return s.categoryRepo.EnsurePath(ctx, categoryPath)
}

func (s *POCService) ensurePOCCategories(ctx context.Context, categories []string) error {
	if s.categoryRepo == nil {
		return nil
	}
	for _, category := range categories {
		if err := s.categoryRepo.EnsurePath(ctx, category); err != nil {
			return err
		}
	}
	return nil
}

func (s *POCService) categoryExists(ctx context.Context, categoryPath string) (bool, error) {
	if s.repo == nil {
		return false, fmt.Errorf("POC repository is not initialized")
	}

	if s.categoryRepo != nil {
		_, err := s.categoryRepo.FindByPath(ctx, categoryPath)
		if err == nil {
			return true, nil
		}
		if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
			return false, err
		}
	}

	count, err := s.repo.CountByCategoryPrefix(ctx, categoryPath)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *POCService) ListPOCs(ctx context.Context, page, pageSize int64, keyword, content, category string, severities []string, tags []string, source string, startDate, endDate string, sortField string, sortOrder int) ([]*model.POC, int64, error) {
	normalizedCategory := normalizePOCCategoryPath(category)
	if strings.TrimSpace(category) != "" && normalizedCategory == "" {
		return nil, 0, ErrInvalidPOCCategory
	}

	filter := model.POCFilter{
		Keyword:    keyword,
		Content:    content,
		Category:   normalizedCategory,
		Severities: severities,
		Tags:       tags,
		Source:     source,
		StartDate:  startDate,
		EndDate:    endDate,
		Page:       page,
		PageSize:   pageSize,
		SortField:  sortField,
		SortOrder:  sortOrder,
	}
	return s.repo.Find(ctx, filter)
}

func (s *POCService) GetPOC(ctx context.Context, id string) (*model.POC, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *POCService) CreatePOCShare(ctx context.Context, pocID string, expireHours *int) (*model.POCShare, error) {
	if s.shareRepo == nil {
		return nil, fmt.Errorf("POC share repository is not initialized")
	}

	poc, err := s.repo.FindByID(ctx, pocID)
	if err != nil {
		return nil, err
	}

	duration, err := normalizePOCShareExpireDuration(expireHours)
	if err != nil {
		return nil, err
	}
	expiresAt := time.Now().UTC().Add(duration)

	for i := 0; i < 3; i++ {
		token, err := generatePOCShareToken()
		if err != nil {
			return nil, err
		}

		share := &model.POCShare{
			POCID:     poc.ID,
			Token:     token,
			ExpiresAt: expiresAt,
		}
		if err := s.shareRepo.Create(ctx, share); err != nil {
			if mongo.IsDuplicateKeyError(err) {
				continue
			}
			return nil, err
		}
		return share, nil
	}

	return nil, fmt.Errorf("failed to generate unique POC share token")
}

func (s *POCService) GetSharedPOC(ctx context.Context, pocID string, token string) (*model.POC, *model.POCShare, error) {
	if s.shareRepo == nil {
		return nil, nil, fmt.Errorf("POC share repository is not initialized")
	}

	token = strings.TrimSpace(token)
	if token == "" {
		return nil, nil, ErrInvalidPOCShareToken
	}

	share, err := s.shareRepo.FindByPOCIDAndToken(ctx, pocID, token)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil, ErrInvalidPOCShareToken
		}
		return nil, nil, err
	}

	if time.Now().After(share.ExpiresAt) {
		return nil, nil, ErrExpiredPOCShareToken
	}

	poc, err := s.repo.FindByID(ctx, pocID)
	if err != nil {
		return nil, nil, err
	}
	return poc, share, nil
}

func (s *POCService) UpdatePOC(ctx context.Context, id string, content string) (*model.POC, error) {
	poc, err := s.repo.FindByID(ctx, id)
	if err != nil {
		slog.ErrorContext(ctx, "POC not found for update",
			slog.String("poc_id", id),
			slog.String("error", err.Error()))
		return nil, err
	}

	// ValidateAndParse combines validation with parsing to avoid duplicate YAML unmarshaling
	template, err := s.scanner.ValidateAndParse(content)
	if err != nil {
		slog.ErrorContext(ctx, "POC validation failed during update",
			slog.String("poc_id", id),
			slog.String("error", err.Error()))
		return nil, err
	}

	// Use ID from already-validated template
	poc.TemplateID = template.Id
	poc.Info = model.POCInfo{
		Name:        template.Info.Name,
		Author:      template.Info.Author,
		Severity:    template.Info.Severity,
		Description: template.Info.Description,
		Tags:        []string(template.Info.Tags),
		Reference:   []string(template.Info.Reference),
	}
	poc.RawContent = content

	if err := s.repo.Update(ctx, poc); err != nil {
		slog.ErrorContext(ctx, "POC update persistence failed",
			slog.String("poc_id", id),
			slog.String("template_id", template.Id),
			slog.String("error", err.Error()))
		return nil, err
	}

	slog.InfoContext(ctx, "POC updated successfully",
		slog.String("poc_id", id),
		slog.String("template_id", template.Id),
		slog.String("name", template.Info.Name))
	return poc, nil
}

func (s *POCService) DeletePOC(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// TestBatchPOCs executes multiple POCs against multiple targets
func (s *POCService) TestBatchPOCs(ctx context.Context, pocIDs []string, targets []string) (map[string]interface{}, error) {
	slog.InfoContext(ctx, "Starting batch POC testing",
		slog.Int("poc_count", len(pocIDs)),
		slog.Int("target_count", len(targets)))

	// 1. Fetch all POCs
	var pocs []*model.POC
	for _, id := range pocIDs {
		poc, err := s.repo.FindByID(ctx, id)
		if err != nil {
			slog.WarnContext(ctx, "POC not found, skipping", slog.String("poc_id", id))
			continue
		}
		pocs = append(pocs, poc)
	}

	if len(pocs) == 0 {
		err := fmt.Errorf("no valid POCs found")
		slog.ErrorContext(ctx, "No valid POCs found", slog.String("error", err.Error()))
		return nil, err
	}

	if len(targets) == 0 {
		err := fmt.Errorf("no targets provided")
		slog.ErrorContext(ctx, "No targets provided", slog.String("error", err.Error()))
		return nil, err
	}

	// 2. Prepare for concurrent execution
	// We'll use a result map to store results: target -> poc_id -> result
	results := make(map[string]map[string]*engine.POCScanResult)
	var mu sync.Mutex

	// Initialize map structure
	for _, t := range targets {
		results[t] = make(map[string]*engine.POCScanResult)
	}

	// Limit concurrency to avoid resource exhaustion
	// M * N tasks
	// Let's use a worker pool or semaphore
	concurrency := 20
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup

	for _, target := range targets {
		for _, poc := range pocs {
			wg.Add(1)
			sem <- struct{}{} // Acquire token

			go func(t string, p *model.POC) {
				defer wg.Done()
				defer func() { <-sem }() // Release token

				// Execute scan
				res, err := s.scanner.Scan(t, p.RawContent)

				mu.Lock()
				defer mu.Unlock()

				if err != nil {
					results[t][p.TemplateID] = &engine.POCScanResult{
						Matched:       false,
						ConsoleOutput: fmt.Sprintf("Error: %v", err),
					}
				} else {
					results[t][p.TemplateID] = res
				}
			}(target, poc)
		}
	}

	wg.Wait()

	slog.InfoContext(ctx, "Batch POC testing completed",
		slog.Int("poc_count", len(pocs)),
		slog.Int("target_count", len(targets)),
		slog.Int("total_tasks", len(targets)*len(pocs)))

	return map[string]interface{}{
		"results": results,
		"summary": map[string]int{
			"targets": len(targets),
			"pocs":    len(pocs),
			"total":   len(targets) * len(pocs),
		},
	}, nil
}

// TestPOC is a wrapper for single execution, maintained for backward compatibility and TaskService
func (s *POCService) TestPOC(ctx context.Context, pocID string, target string) (*engine.POCScanResult, error) {
	poc, err := s.repo.FindByID(ctx, pocID)
	if err != nil {
		return nil, err
	}

	return s.scanner.Scan(target, poc.RawContent)
}

func normalizePOCShareExpireDuration(expireHours *int) (time.Duration, error) {
	if expireHours == nil {
		return time.Duration(defaultPOCShareExpireHours) * time.Hour, nil
	}
	if *expireHours <= 0 {
		return 0, ErrInvalidPOCShareExpireHours
	}
	return time.Duration(*expireHours) * time.Hour, nil
}

func generatePOCShareToken() (string, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}
