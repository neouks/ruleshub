package repository

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"ruleshub/internal/model"
)

type POCCategoryRepository struct {
	*BaseRepository[*model.POCCategory]
}

func NewPOCCategoryRepository(db *MongoDB) *POCCategoryRepository {
	return &POCCategoryRepository{
		BaseRepository: NewBaseRepository[*model.POCCategory](db.DB, "poc_categories"),
	}
}

func (r *POCCategoryRepository) EnsureIndexes(ctx context.Context) error {
	return r.EnsureIndex(ctx, bson.D{{Key: "path", Value: 1}}, true)
}

func (r *POCCategoryRepository) FindByPath(ctx context.Context, path string) (*model.POCCategory, error) {
	var category model.POCCategory
	if err := r.collection.FindOne(ctx, bson.M{"path": path}).Decode(&category); err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *POCCategoryRepository) EnsurePath(ctx context.Context, path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}

	now := time.Now()
	_, err := r.collection.UpdateOne(
		ctx,
		bson.M{"path": path},
		bson.M{
			"$set": bson.M{
				"updated_at": now,
			},
			"$setOnInsert": bson.M{
				"path":       path,
				"created_at": now,
			},
		},
		options.Update().SetUpsert(true),
	)
	return err
}

func (r *POCCategoryRepository) ListPaths(ctx context.Context) ([]string, error) {
	values, err := r.collection.Distinct(ctx, "path", bson.M{
		"path": bson.M{"$ne": ""},
	})
	if err != nil {
		return nil, err
	}

	paths := make([]string, 0, len(values))
	for _, value := range values {
		path, ok := value.(string)
		if !ok {
			continue
		}
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		paths = append(paths, path)
	}

	sort.Strings(paths)
	return paths, nil
}

func (r *POCCategoryRepository) CreateCategory(ctx context.Context, path string) (*model.POCCategory, bool, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, false, errors.New("empty category path")
	}

	item := &model.POCCategory{Path: path}
	if err := r.Create(ctx, item); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			existing, findErr := r.FindByPath(ctx, path)
			if findErr != nil {
				return nil, false, findErr
			}
			return existing, false, nil
		}
		return nil, false, err
	}
	return item, true, nil
}

func (r *POCCategoryRepository) DeleteByPrefix(ctx context.Context, prefix string) (int64, error) {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return 0, nil
	}

	res, err := r.collection.DeleteMany(ctx, bson.M{
		"path": bson.M{
			"$regex": "^" + regexp.QuoteMeta(prefix) + "(?:/|$)",
		},
	})
	if err != nil {
		return 0, err
	}
	return res.DeletedCount, nil
}
