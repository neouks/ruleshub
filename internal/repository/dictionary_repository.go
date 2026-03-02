package repository

import (
	"context"
	"sort"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"ruleshub/internal/model"
)

type DictionaryRepository struct {
	*BaseRepository[*model.Dictionary]
}

func NewDictionaryRepository(db *MongoDB) *DictionaryRepository {
	return &DictionaryRepository{
		BaseRepository: NewBaseRepository[*model.Dictionary](db.DB, "dictionaries"),
	}
}

func (r *DictionaryRepository) ListTypes(ctx context.Context) ([]string, error) {
	typeValues, err := r.collection.Distinct(ctx, "type", bson.M{
		"type": bson.M{"$ne": ""},
	})
	if err != nil {
		return nil, err
	}
	categoryValues, err := r.collection.Distinct(ctx, "category", bson.M{
		"category": bson.M{"$ne": ""},
	})
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{})
	types := make([]string, 0, len(typeValues)+len(categoryValues))
	types = appendUniqueTrimmedStrings(types, seen, typeValues)
	types = appendUniqueTrimmedStrings(types, seen, categoryValues)

	sort.Strings(types)
	return types, nil
}

func (r *DictionaryRepository) CountByType(ctx context.Context, dictType string) (int64, error) {
	filter := bson.M{
		"$or": []bson.M{
			{"type": dictType},
			{"category": dictType},
		},
	}
	return r.Count(ctx, filter)
}

func (r *DictionaryRepository) UpdateTypeByType(ctx context.Context, oldType, newType string) (int64, error) {
	now := time.Now()
	res, err := r.collection.UpdateMany(ctx, bson.M{
		"$or": []bson.M{
			{"type": oldType},
			{"category": oldType},
		},
	}, bson.M{
		"$set": bson.M{
			"type":       newType,
			"category":   newType,
			"updated_at": now,
		},
	})
	if err != nil {
		return 0, err
	}
	return res.ModifiedCount, nil
}

func (r *DictionaryRepository) SyncCategoryField(ctx context.Context, category string) (int64, error) {
	res, err := r.collection.UpdateMany(ctx, bson.M{
		"type": category,
		"$or": []bson.M{
			{"category": bson.M{"$exists": false}},
			{"category": ""},
		},
	}, bson.M{
		"$set": bson.M{
			"category": category,
		},
	})
	if err != nil {
		return 0, err
	}
	return res.ModifiedCount, nil
}

func appendUniqueTrimmedStrings(out []string, seen map[string]struct{}, values []interface{}) []string {
	for _, value := range values {
		item, ok := value.(string)
		if !ok {
			continue
		}
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, exists := seen[item]; exists {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}
