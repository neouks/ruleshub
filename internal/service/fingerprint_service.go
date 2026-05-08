package service

import (
	"context"
	"strings"

	"ruleshub/internal/engine"
	"ruleshub/internal/model"
	"ruleshub/internal/repository"
)

type FingerprintService struct {
	repo    *repository.FingerprintRepository
	scanner engine.FingerprintScanner
}

type FingerprintUpdateInput struct {
	Name      *string
	DSL       *[]string
	Tags      *[]string
	Path      *[]string
	Condition *string
}

func NewFingerprintService(repo *repository.FingerprintRepository, scanner engine.FingerprintScanner) *FingerprintService {
	return &FingerprintService{
		repo:    repo,
		scanner: scanner,
	}
}

func (s *FingerprintService) CreateFingerprint(ctx context.Context, name string, dsl []string, tags []string, path []string, condition string) (*model.Fingerprint, error) {
	fp := &model.Fingerprint{
		Name:      name,
		DSL:       dsl,
		Tags:      tags,
		Path:      path,
		Condition: normalizeFingerprintCondition(condition),
	}
	if err := s.repo.Create(ctx, fp); err != nil {
		return nil, err
	}
	return fp, nil
}

func (s *FingerprintService) ListFingerprints(ctx context.Context, page, pageSize int64, keyword string, sortField string, sortOrder int) ([]*model.Fingerprint, int64, error) {
	filter := model.FingerprintFilter{
		Keyword:   keyword,
		Page:      page,
		PageSize:  pageSize,
		SortField: sortField,
		SortOrder: sortOrder,
	}
	return s.repo.Find(ctx, filter)
}

func (s *FingerprintService) GetFingerprint(ctx context.Context, id string) (*model.Fingerprint, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *FingerprintService) UpdateFingerprint(ctx context.Context, id string, input FingerprintUpdateInput) (*model.Fingerprint, error) {
	fp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	applyFingerprintUpdate(fp, input)
	if err := s.repo.Update(ctx, fp); err != nil {
		return nil, err
	}
	return fp, nil
}

func (s *FingerprintService) DeleteFingerprint(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *FingerprintService) TestFingerprint(ctx context.Context, fpID string, target string) (bool, error) {
	fp, err := s.repo.FindByID(ctx, fpID)
	if err != nil {
		return false, err
	}
	return s.scanner.Scan(target, fp.DSL, fp.Path, fp.Condition)
}

func normalizeFingerprintCondition(raw string) string {
	if strings.EqualFold(strings.TrimSpace(raw), "and") {
		return "and"
	}
	return "or"
}

func applyFingerprintUpdate(fp *model.Fingerprint, input FingerprintUpdateInput) {
	if fp == nil {
		return
	}
	if input.Name != nil {
		fp.Name = *input.Name
	}
	if input.DSL != nil {
		fp.DSL = *input.DSL
	}
	if input.Tags != nil {
		fp.Tags = *input.Tags
	}
	if input.Path != nil {
		fp.Path = *input.Path
	}
	if input.Condition != nil {
		fp.Condition = normalizeFingerprintCondition(*input.Condition)
	}
}
