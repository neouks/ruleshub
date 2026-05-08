package repository

import (
	"context"
	"regexp"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
	"ruleshub/internal/model"
)

type FingerprintRepository struct {
	*BaseRepository[*model.Fingerprint]
}

func NewFingerprintRepository(db *MongoDB) *FingerprintRepository {
	return &FingerprintRepository{
		BaseRepository: NewBaseRepository[*model.Fingerprint](db.DB, "fingerprints"),
	}
}

func (r *FingerprintRepository) EnsureIndexes(ctx context.Context) error {
	return r.EnsureIndex(ctx, bson.D{{Key: "name", Value: 1}}, true)
}

func (r *FingerprintRepository) Find(ctx context.Context, f model.FingerprintFilter) ([]*model.Fingerprint, int64, error) {
	filter := bson.M{}
	keyword := strings.TrimSpace(f.Keyword)
	if keyword != "" {
		filter["name"] = bson.M{"$regex": regexp.QuoteMeta(keyword), "$options": "i"}
	}

	total, err := r.Count(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	skip := (f.Page - 1) * f.PageSize
	opts := options.Find().SetLimit(f.PageSize).SetSkip(skip)
	if f.SortField != "" {
		opts.SetSort(bson.D{{Key: f.SortField, Value: f.SortOrder}})
	} else {
		opts.SetSort(bson.D{{Key: "updated_at", Value: -1}})
	}

	items, err := r.ListWithOpts(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}
