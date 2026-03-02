package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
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
}

var ErrInvalidPOCCategory = errors.New("invalid POC category path")
var ErrPOCCategoryNotFound = errors.New("POC category not found")
var ErrPOCCategoryAlreadyExists = errors.New("POC category already exists")
var ErrInvalidPOCShareToken = errors.New("invalid POC share token")
var ErrExpiredPOCShareToken = errors.New("POC share link expired")
var ErrInvalidPOCShareExpireHours = errors.New("invalid POC share expire hours")

const defaultPOCShareExpireHours = 6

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
