package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"ruleshub/internal/model"
	"ruleshub/internal/repository"
)

type DictionaryService struct {
	repo         *repository.DictionaryRepository
	categoryRepo *repository.DictionaryCategoryRepository
}

var ErrInvalidDictionaryCategory = errors.New("invalid dictionary category")
var ErrInvalidDictionaryContent = errors.New("invalid dictionary content")
var ErrDictionaryCategoryNotFound = errors.New("dictionary category not found")
var ErrDictionaryCategoryAlreadyExists = errors.New("dictionary category already exists")
var ErrDictionaryCategoryInUse = errors.New("dictionary category is in use")

func NewDictionaryService(repo *repository.DictionaryRepository, categoryRepo *repository.DictionaryCategoryRepository) *DictionaryService {
	return &DictionaryService{
		repo:         repo,
		categoryRepo: categoryRepo,
	}
}

func (s *DictionaryService) CreateDictionary(ctx context.Context, name, rawCategory, desc string, content []string, contentText string) (*model.Dictionary, error) {
	category := normalizeDictionaryCategory(rawCategory)
	if category == "" {
		category = "general"
	}
	lines, text := normalizeDictionaryContent(content, contentText)
	if len(lines) == 0 {
		return nil, ErrInvalidDictionaryContent
	}
	if err := s.ensureDictionaryCategory(ctx, category); err != nil {
		return nil, err
	}

	dict := &model.Dictionary{
		Name:        strings.TrimSpace(name),
		Type:        category,
		Category:    category,
		Description: desc,
		Content:     lines,
		ContentText: text,
		Count:       len(lines),
	}
	if err := s.repo.Create(ctx, dict); err != nil {
		return nil, err
	}
	return dict, nil
}

func (s *DictionaryService) ListDictionaries(ctx context.Context, page, pageSize int64, keyword, rawCategory string) ([]*model.Dictionary, int64, error) {
	category := normalizeDictionaryCategory(rawCategory)
	if strings.TrimSpace(rawCategory) != "" && category == "" {
		return nil, 0, ErrInvalidDictionaryCategory
	}

	filter := buildDictionaryListFilter(keyword, category)
	total, err := s.repo.Count(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	skip := (page - 1) * pageSize
	dicts, err := s.repo.List(ctx, filter, pageSize, skip)
	if err != nil {
		return nil, 0, err
	}

	for _, dict := range dicts {
		enrichDictionaryModel(dict)
	}
	return dicts, total, nil
}

func (s *DictionaryService) UpdateDictionary(ctx context.Context, id, name, rawCategory, desc string, content []string, contentText string) (*model.Dictionary, error) {
	category := normalizeDictionaryCategory(rawCategory)
	if category == "" {
		category = "general"
	}
	lines, text := normalizeDictionaryContent(content, contentText)
	if len(lines) == 0 {
		return nil, ErrInvalidDictionaryContent
	}
	if err := s.ensureDictionaryCategory(ctx, category); err != nil {
		return nil, err
	}

	dict, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	dict.Name = strings.TrimSpace(name)
	dict.Type = category
	dict.Category = category
	dict.Description = desc
	dict.Content = lines
	dict.ContentText = text
	dict.Count = len(lines)

	if err := s.repo.Update(ctx, dict); err != nil {
		return nil, err
	}
	return dict, nil
}

func (s *DictionaryService) DeleteDictionary(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *DictionaryService) GetDictionary(ctx context.Context, id string) (*model.Dictionary, error) {
	dict, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	enrichDictionaryModel(dict)
	return dict, nil
}

func (s *DictionaryService) GetDictionaryByName(ctx context.Context, name string) (*model.Dictionary, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, mongo.ErrNoDocuments
	}

	dict, err := s.repo.FindByName(ctx, name)
	if err != nil {
		return nil, err
	}
	enrichDictionaryModel(dict)
	return dict, nil
}

func (s *DictionaryService) GetDictionaryByNameRaw(ctx context.Context, name string) (*model.Dictionary, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, mongo.ErrNoDocuments
	}

	return s.repo.FindByName(ctx, name)
}

func (s *DictionaryService) ListDictionaryCategories(ctx context.Context, keyword string) ([]string, error) {
	typesFromDictionaries, err := s.repo.ListTypes(ctx)
	if err != nil {
		return nil, err
	}

	categories := typesFromDictionaries
	if s.categoryRepo != nil {
		stored, err := s.categoryRepo.ListNames(ctx)
		if err != nil {
			return nil, err
		}
		categories = mergeDictionaryCategories(stored, typesFromDictionaries)
	}

	return filterDictionaryCategoriesByKeyword(categories, keyword), nil
}

func (s *DictionaryService) ListDictionaryCategoryStats(ctx context.Context, keyword string) ([]repository.DictionaryCategoryCount, error) {
	stats, err := s.repo.CountByCategories(ctx)
	if err != nil {
		return nil, err
	}

	keyword = strings.ToLower(strings.TrimSpace(keyword))
	filtered := make([]repository.DictionaryCategoryCount, 0, len(stats))
	for _, item := range stats {
		item.Name = normalizeDictionaryCategory(item.Name)
		if item.Name == "" {
			continue
		}
		if keyword == "" || strings.Contains(strings.ToLower(item.Name), keyword) {
			filtered = append(filtered, item)
		}
	}
	return filtered, nil
}

func (s *DictionaryService) CreateDictionaryCategory(ctx context.Context, rawName string) (*model.DictionaryCategory, bool, error) {
	if s.categoryRepo == nil {
		return nil, false, fmt.Errorf("dictionary category repository is not initialized")
	}

	name := normalizeDictionaryCategory(rawName)
	if name == "" {
		return nil, false, ErrInvalidDictionaryCategory
	}

	item, created, err := s.categoryRepo.CreateCategory(ctx, name)
	if err != nil {
		return nil, false, err
	}
	return item, created, nil
}

func (s *DictionaryService) UpdateDictionaryCategory(ctx context.Context, rawOldName, rawNewName string) (int64, error) {
	oldName := normalizeDictionaryCategory(rawOldName)
	newName := normalizeDictionaryCategory(rawNewName)
	if oldName == "" || newName == "" {
		return 0, ErrInvalidDictionaryCategory
	}
	if oldName == newName {
		return 0, nil
	}

	exists, err := s.dictionaryCategoryExists(ctx, oldName)
	if err != nil {
		return 0, err
	}
	if !exists {
		return 0, ErrDictionaryCategoryNotFound
	}

	targetExists, err := s.dictionaryCategoryExists(ctx, newName)
	if err != nil {
		return 0, err
	}
	if targetExists {
		return 0, ErrDictionaryCategoryAlreadyExists
	}

	updatedDictionaries, err := s.repo.UpdateTypeByType(ctx, oldName, newName)
	if err != nil {
		return 0, err
	}

	if s.categoryRepo != nil {
		if _, err := s.categoryRepo.DeleteByName(ctx, oldName); err != nil {
			return 0, err
		}
		if err := s.categoryRepo.EnsureName(ctx, newName); err != nil {
			return 0, err
		}
	}

	return updatedDictionaries, nil
}

func (s *DictionaryService) DeleteDictionaryCategory(ctx context.Context, rawName string) error {
	name := normalizeDictionaryCategory(rawName)
	if name == "" {
		return ErrInvalidDictionaryCategory
	}

	exists, err := s.dictionaryCategoryExists(ctx, name)
	if err != nil {
		return err
	}
	if !exists {
		return ErrDictionaryCategoryNotFound
	}

	count, err := s.repo.CountByType(ctx, name)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrDictionaryCategoryInUse
	}

	if s.categoryRepo == nil {
		return nil
	}

	deleted, err := s.categoryRepo.DeleteByName(ctx, name)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrDictionaryCategoryNotFound
	}
	return nil
}

func (s *DictionaryService) ensureDictionaryCategory(ctx context.Context, category string) error {
	if s.categoryRepo == nil {
		return nil
	}
	return s.categoryRepo.EnsureName(ctx, category)
}

func (s *DictionaryService) dictionaryCategoryExists(ctx context.Context, name string) (bool, error) {
	if s.categoryRepo != nil {
		_, err := s.categoryRepo.FindByName(ctx, name)
		if err == nil {
			return true, nil
		}
		if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
			return false, err
		}
	}

	count, err := s.repo.CountByType(ctx, name)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func buildDictionaryListFilter(keyword, category string) bson.M {
	conditions := make([]bson.M, 0, 2)

	if category != "" {
		conditions = append(conditions, bson.M{
			"$or": []bson.M{
				{"type": category},
				{"category": category},
			},
		})
	}

	keyword = strings.TrimSpace(keyword)
	if keyword != "" {
		escapedKeyword := regexp.QuoteMeta(keyword)
		conditions = append(conditions, bson.M{
			"$or": []bson.M{
				{"name": bson.M{"$regex": escapedKeyword, "$options": "i"}},
				{"type": bson.M{"$regex": escapedKeyword, "$options": "i"}},
				{"category": bson.M{"$regex": escapedKeyword, "$options": "i"}},
			},
		})
	}

	switch len(conditions) {
	case 0:
		return bson.M{}
	case 1:
		return conditions[0]
	default:
		return bson.M{"$and": conditions}
	}
}

func normalizeDictionaryCategory(raw string) string {
	return strings.TrimSpace(raw)
}

func normalizeDictionaryContent(content []string, contentText string) ([]string, string) {
	if strings.TrimSpace(contentText) != "" {
		lines := splitDictionaryContentText(contentText)
		return lines, joinDictionaryContentLines(lines)
	}

	lines := normalizeDictionaryLines(content)
	return lines, joinDictionaryContentLines(lines)
}

func normalizeDictionaryLines(content []string) []string {
	lines := make([]string, 0, len(content))
	for _, item := range content {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		lines = append(lines, item)
	}
	return lines
}

func splitDictionaryContentText(contentText string) []string {
	contentText = strings.ReplaceAll(contentText, "\r\n", "\n")
	contentText = strings.ReplaceAll(contentText, "\r", "\n")
	parts := strings.Split(contentText, "\n")
	return normalizeDictionaryLines(parts)
}

func joinDictionaryContentLines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n")
}

func enrichDictionaryModel(dict *model.Dictionary) {
	if dict == nil {
		return
	}

	dict.Type = strings.TrimSpace(dict.Type)
	dict.Category = strings.TrimSpace(dict.Category)
	if dict.Category == "" {
		dict.Category = dict.Type
	}
	if dict.Type == "" {
		dict.Type = dict.Category
	}

	if len(dict.Content) == 0 && strings.TrimSpace(dict.ContentText) != "" {
		dict.Content = splitDictionaryContentText(dict.ContentText)
	}
	if strings.TrimSpace(dict.ContentText) == "" && len(dict.Content) > 0 {
		dict.ContentText = joinDictionaryContentLines(normalizeDictionaryLines(dict.Content))
	}
	dict.Count = len(dict.Content)
}

func mergeDictionaryCategories(groups ...[]string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0)

	for _, group := range groups {
		for _, item := range group {
			item = normalizeDictionaryCategory(item)
			if item == "" {
				continue
			}
			if _, ok := seen[item]; ok {
				continue
			}
			seen[item] = struct{}{}
			result = append(result, item)
		}
	}

	sort.Strings(result)
	return result
}

func filterDictionaryCategoriesByKeyword(categories []string, keyword string) []string {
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
