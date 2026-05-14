package service

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"ruleshub/internal/repository"
)

type DashboardService struct {
	pocRepo  *repository.POCRepository
	fpRepo   *repository.FingerprintRepository
	dictRepo *repository.DictionaryRepository
}

func NewDashboardService(pocRepo *repository.POCRepository, fpRepo *repository.FingerprintRepository, dictRepo *repository.DictionaryRepository) *DashboardService {
	return &DashboardService{
		pocRepo:  pocRepo,
		fpRepo:   fpRepo,
		dictRepo: dictRepo,
	}
}

type TagStats struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

type SeverityStats struct {
	Severity string `json:"severity"`
	Count    int    `json:"count"`
}

type SourceStats struct {
	Source string `json:"source"`
	Count  int    `json:"count"`
}

type DashboardStats struct {
	POCCount                 int64           `json:"poc_count"`
	FingerprintCount         int64           `json:"fingerprint_count"`
	DictionaryCount          int64           `json:"dictionary_count"`
	POCTagStats              []TagStats      `json:"poc_tag_stats"`
	POCSeverityStats         []SeverityStats `json:"poc_severity_stats"`
	POCSourceStats           []SourceStats   `json:"poc_source_stats"`
	Sources                  []string        `json:"sources"`
	NewPOCsLast7Days         int64           `json:"new_pocs_last_7_days"`
	NewFingerprintsLast7Days int64           `json:"new_fingerprints_last_7_days"`
}

func (s *DashboardService) GetStats(ctx context.Context) (*DashboardStats, error) {
	// 1. Basic Counts
	pocCount, err := s.pocRepo.Count(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	fpCount, err := s.fpRepo.Count(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	dictCount, err := s.dictRepo.Count(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	// 2. POC Tags Stats
	tagStats, err := s.pocRepo.CountTags(ctx)
	if err != nil {
		return nil, err
	}
	var pocTagStats []TagStats
	for _, t := range tagStats {
		pocTagStats = append(pocTagStats, TagStats{Tag: t.ID, Count: t.Count})
	}

	// 3. POC Severity Stats
	severityStats, err := s.pocRepo.CountSeverity(ctx)
	if err != nil {
		return nil, err
	}
	var pocSeverityStats []SeverityStats
	for _, s := range severityStats {
		pocSeverityStats = append(pocSeverityStats, SeverityStats{Severity: s.ID, Count: s.Count})
	}

	// 4. POC Source Stats
	sourceStats, err := s.pocRepo.CountSources(ctx)
	if err != nil {
		return nil, err
	}
	var pocSourceStats []SourceStats
	for _, item := range sourceStats {
		source := item.ID
		if source == "" {
			continue
		}
		pocSourceStats = append(pocSourceStats, SourceStats{Source: source, Count: item.Count})
	}

	// 5. New POCs Last 7 Days
	last7Days := time.Now().AddDate(0, 0, -7)
	newPOCsCount, err := s.pocRepo.Count(ctx, bson.M{"created_at": bson.M{"$gte": last7Days}})
	if err != nil {
		return nil, err
	}

	// 6. Sources
	sources, err := s.pocRepo.ListSources(ctx)
	if err != nil {
		return nil, err
	}

	// 7. New Fingerprints Last 7 Days
	newFPsCount, err := s.fpRepo.Count(ctx, bson.M{"created_at": bson.M{"$gte": last7Days}})
	if err != nil {
		return nil, err
	}

	return &DashboardStats{
		POCCount:                 pocCount,
		FingerprintCount:         fpCount,
		DictionaryCount:          dictCount,
		POCTagStats:              pocTagStats,
		POCSeverityStats:         pocSeverityStats,
		POCSourceStats:           pocSourceStats,
		Sources:                  sources,
		NewPOCsLast7Days:         newPOCsCount,
		NewFingerprintsLast7Days: newFPsCount,
	}, nil
}
