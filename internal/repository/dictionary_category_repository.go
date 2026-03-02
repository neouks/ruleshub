package repository

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"ruleshub/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type DictionaryCategoryRepository struct {
	*BaseRepository[*model.DictionaryCategory]
}

func NewDictionaryCategoryRepository(db *MongoDB) *DictionaryCategoryRepository {
	return &DictionaryCategoryRepository{
		BaseRepository: NewBaseRepository[*model.DictionaryCategory](db.DB, "dictionary_categories"),
	}
}

func (r *DictionaryCategoryRepository) EnsureIndexes(ctx context.Context) error {
	return r.EnsureIndex(ctx, bson.D{{Key: "name", Value: 1}}, true)
}

func (r *DictionaryCategoryRepository) FindByName(ctx context.Context, name string) (*model.DictionaryCategory, error) {
	var category model.DictionaryCategory
	if err := r.collection.FindOne(ctx, bson.M{"name": name}).Decode(&category); err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *DictionaryCategoryRepository) EnsureName(ctx context.Context, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}

	now := time.Now()
	_, err := r.collection.UpdateOne(
		ctx,
		bson.M{"name": name},
		bson.M{
			"$set": bson.M{
				"updated_at": now,
			},
			"$setOnInsert": bson.M{
				"name":       name,
				"created_at": now,
			},
		},
		options.Update().SetUpsert(true),
	)
	return err
}

func (r *DictionaryCategoryRepository) ListNames(ctx context.Context) ([]string, error) {
	values, err := r.collection.Distinct(ctx, "name", bson.M{
		"name": bson.M{"$ne": ""},
	})
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(values))
	for _, value := range values {
		name, ok := value.(string)
		if !ok {
			continue
		}
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		names = append(names, name)
	}

	sort.Strings(names)
	return names, nil
}

func (r *DictionaryCategoryRepository) CreateCategory(ctx context.Context, name string) (*model.DictionaryCategory, bool, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, false, errors.New("empty dictionary category name")
	}

	item := &model.DictionaryCategory{Name: name}
	if err := r.Create(ctx, item); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			existing, findErr := r.FindByName(ctx, name)
			if findErr != nil {
				return nil, false, findErr
			}
			return existing, false, nil
		}
		return nil, false, err
	}
	return item, true, nil
}

func (r *DictionaryCategoryRepository) DeleteByName(ctx context.Context, name string) (bool, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return false, nil
	}

	res, err := r.collection.DeleteOne(ctx, bson.M{"name": name})
	if err != nil {
		return false, err
	}
	return res.DeletedCount > 0, nil
}
