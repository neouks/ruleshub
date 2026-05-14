package repository

import (
	"context"
	"sort"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
	"ruleshub/internal/model"
)

type DictionaryRepository struct {
	*BaseRepository[*model.Dictionary]
}

type DictionaryCategoryCount struct {
	Name  string `bson:"name" json:"name"`
	Count int64  `bson:"count" json:"count"`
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

func (r *DictionaryRepository) CountByCategories(ctx context.Context) ([]DictionaryCategoryCount, error) {
	pipeline := []bson.M{
		{"$project": bson.M{
			"category_name": bson.M{
				"$cond": []interface{}{
					bson.M{"$and": []interface{}{
						bson.M{"$ne": []interface{}{"$category", ""}},
						bson.M{"$ne": []interface{}{"$category", nil}},
					}},
					"$category",
					"$type",
				},
			},
		}},
		{"$match": bson.M{"category_name": bson.M{"$nin": []interface{}{"", nil}}}},
		{"$group": bson.M{"_id": "$category_name", "count": bson.M{"$sum": 1}}},
		{"$sort": bson.M{"count": -1, "_id": 1}},
	}
	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var raw []struct {
		ID    string `bson:"_id"`
		Count int64  `bson:"count"`
	}
	if err := cursor.All(ctx, &raw); err != nil {
		return nil, err
	}

	results := make([]DictionaryCategoryCount, 0, len(raw))
	for _, item := range raw {
		name := strings.TrimSpace(item.ID)
		if name == "" {
			continue
		}
		results = append(results, DictionaryCategoryCount{
			Name:  name,
			Count: item.Count,
		})
	}
	return results, nil
}

func (r *DictionaryRepository) FindByName(ctx context.Context, name string) (*model.Dictionary, error) {
	var dict model.Dictionary
	err := r.collection.FindOne(
		ctx,
		bson.M{"name": name},
		options.FindOne().SetSort(bson.D{
			{Key: "updated_at", Value: -1},
			{Key: "_id", Value: -1},
		}),
	).Decode(&dict)
	if err != nil {
		return nil, err
	}
	return &dict, nil
}

func (r *DictionaryRepository) List(ctx context.Context, filter bson.M, limit, skip int64) ([]*model.Dictionary, error) {
	opts := options.Find().
		SetLimit(limit).
		SetSkip(skip).
		SetSort(bson.D{
			{Key: "updated_at", Value: -1},
			{Key: "_id", Value: -1},
		})
	return r.ListWithOpts(ctx, filter, opts)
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
