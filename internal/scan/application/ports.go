package application

import (
	"context"

	"ruleshub/internal/engine"
	"ruleshub/internal/model"
)

type POCProvider interface {
	ListPOCs(ctx context.Context, page, pageSize int64, keyword, content, category string, severities []string, tags []string, source string, startDate, endDate string, sortField string, sortOrder int) ([]*model.POC, int64, error)
	TestPOC(ctx context.Context, pocID string, target string) (*engine.POCScanResult, error)
}

type FingerprintProvider interface {
	ListFingerprints(ctx context.Context, page, pageSize int64, keyword string, sortField string, sortOrder int) ([]*model.Fingerprint, int64, error)
	TestFingerprint(ctx context.Context, fpID string, target string) (bool, error)
}

type DictionaryProvider interface {
	GetDictionary(ctx context.Context, id string) (*model.Dictionary, error)
	GetDictionaryByName(ctx context.Context, name string) (*model.Dictionary, error)
}
