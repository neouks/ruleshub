package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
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
	if f.Keyword != "" {
		filter["name"] = bson.M{"$regex": f.Keyword, "$options": "i"}
	}

	total, err := r.Count(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	skip := (f.Page - 1) * f.PageSize
	items, err := r.List(ctx, filter, f.PageSize, skip)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}
