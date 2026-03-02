package service

import (
	"context"

	"ruleshub/internal/engine"
	"ruleshub/internal/model"
	"ruleshub/internal/repository"
)

type FingerprintService struct {
	repo    *repository.FingerprintRepository
	scanner engine.FingerprintScanner
}

func NewFingerprintService(repo *repository.FingerprintRepository, scanner engine.FingerprintScanner) *FingerprintService {
	return &FingerprintService{
		repo:    repo,
		scanner: scanner,
	}
}

func (s *FingerprintService) CreateFingerprint(ctx context.Context, name string, dsl []string, tags []string, path []string) (*model.Fingerprint, error) {
	fp := &model.Fingerprint{
		Name: name,
		DSL:  dsl,
		Tags: tags,
		Path: path,
	}
	if err := s.repo.Create(ctx, fp); err != nil {
		return nil, err
	}
	return fp, nil
}

func (s *FingerprintService) ListFingerprints(ctx context.Context, page, pageSize int64, keyword string) ([]*model.Fingerprint, int64, error) {
	filter := model.FingerprintFilter{
		Keyword:  keyword,
		Page:     page,
		PageSize: pageSize,
	}
	return s.repo.Find(ctx, filter)
}

func (s *FingerprintService) GetFingerprint(ctx context.Context, id string) (*model.Fingerprint, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *FingerprintService) UpdateFingerprint(ctx context.Context, id, name string, dsl []string, tags []string, path []string) (*model.Fingerprint, error) {
	fp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	fp.Name = name
	fp.DSL = dsl
	fp.Tags = tags
	fp.Path = path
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
	return s.scanner.Scan(target, fp.DSL)
}
