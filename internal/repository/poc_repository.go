package repository

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"ruleshub/internal/model"
)

type POCRepository struct {
	*BaseRepository[*model.POC]
}

func NewPOCRepository(db *MongoDB) *POCRepository {
	return &POCRepository{
		BaseRepository: NewBaseRepository[*model.POC](db.DB, "pocs"),
	}
}

func (r *POCRepository) EnsureIndexes(ctx context.Context) error {
	if err := r.EnsureIndex(ctx, bson.D{{Key: "info.name", Value: 1}}, false); err != nil {
		return err
	}
	if err := r.EnsureIndex(ctx, bson.D{{Key: "template_id", Value: 1}}, true); err != nil {
		return err
	}
	return nil
}

func (r *POCRepository) Find(ctx context.Context, f model.POCFilter) ([]*model.POC, int64, error) {
	filter := buildPOCFindFilter(f)

	total, err := r.Count(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	skip := (f.Page - 1) * f.PageSize
	opts := options.Find().
		SetLimit(f.PageSize).
		SetSkip(skip).
		SetProjection(bson.M{"raw_content": 0})

	if f.SortField != "" {
		opts.SetSort(bson.D{{Key: f.SortField, Value: f.SortOrder}})
	} else {
		opts.SetSort(bson.D{{Key: "updated_at", Value: -1}})
	}

	pocs, err := r.ListWithOpts(ctx, filter, opts)
	return pocs, total, err
}

func buildPOCFindFilter(f model.POCFilter) bson.M {
	filter := bson.M{}

	keyword := strings.TrimSpace(f.Keyword)
	if keyword != "" {
		escapedKeyword := regexp.QuoteMeta(keyword)
		filter["$or"] = []bson.M{
			{"info.name": bson.M{"$regex": escapedKeyword, "$options": "i"}},
			{"template_id": bson.M{"$regex": escapedKeyword, "$options": "i"}},
		}
	}

	content := strings.TrimSpace(f.Content)
	if content != "" {
		filter["raw_content"] = bson.M{"$regex": regexp.QuoteMeta(content), "$options": "i"}
	}

	if f.Category != "" {
		// Match category itself or any file under this category.
		filter["file_path"] = bson.M{
			"$regex": buildPOCCategoryPrefixRegex(f.Category),
		}
	}

	if len(f.Severities) > 0 {
		filter["info.severity"] = bson.M{"$in": f.Severities}
	}

	if len(f.Tags) > 0 {
		filter["info.tags"] = bson.M{"$all": f.Tags}
	}

	if f.Source != "" {
		filter["source"] = f.Source
	}

	if f.StartDate != "" || f.EndDate != "" {
		dateFilter := bson.M{}
		if f.StartDate != "" {
			t, err := time.Parse("2006-01-02", f.StartDate)
			if err == nil {
				dateFilter["$gte"] = t
			}
		}
		if f.EndDate != "" {
			t, err := time.Parse("2006-01-02", f.EndDate)
			if err == nil {
				// Add 24h to include the end date fully
				dateFilter["$lt"] = t.Add(24 * time.Hour)
			}
		}
		if len(dateFilter) > 0 {
			filter["created_at"] = dateFilter
		}
	}

	return filter
}

type AggregationResult struct {
	ID    string `bson:"_id"`
	Count int    `bson:"count"`
}

func (r *POCRepository) CountTags(ctx context.Context) ([]AggregationResult, error) {
	pipeline := []bson.M{
		{"$unwind": "$info.tags"},
		{"$group": bson.M{"_id": "$info.tags", "count": bson.M{"$sum": 1}}},
		{"$sort": bson.M{"count": -1}},
		{"$limit": 10},
	}
	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var results []AggregationResult
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	return results, nil
}

func (r *POCRepository) CountSeverity(ctx context.Context) ([]AggregationResult, error) {
	pipeline := []bson.M{
		{"$group": bson.M{"_id": "$info.severity", "count": bson.M{"$sum": 1}}},
		{"$sort": bson.M{"count": -1}},
	}
	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var results []AggregationResult
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	return results, nil
}

func (r *POCRepository) CountSources(ctx context.Context) ([]AggregationResult, error) {
	pipeline := []bson.M{
		{"$match": bson.M{"source": bson.M{"$type": "string", "$ne": ""}}},
		{"$group": bson.M{"_id": "$source", "count": bson.M{"$sum": 1}}},
		{"$sort": bson.M{"count": -1}},
	}
	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var results []AggregationResult
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	return results, nil
}

func (r *POCRepository) ListSources(ctx context.Context) ([]string, error) {
	values, err := r.collection.Distinct(ctx, "source", bson.M{})
	if err != nil {
		return nil, err
	}

	sources := make([]string, 0, len(values))
	for _, value := range values {
		source, ok := value.(string)
		if !ok {
			continue
		}
		if source == "" {
			continue
		}
		sources = append(sources, source)
	}
	sort.Strings(sources)
	return sources, nil
}

func (r *POCRepository) ListFilePaths(ctx context.Context) ([]string, error) {
	values, err := r.collection.Distinct(ctx, "file_path", bson.M{
		"file_path": bson.M{"$ne": ""},
	})
	if err != nil {
		return nil, err
	}

	filePaths := make([]string, 0, len(values))
	for _, value := range values {
		filePath, ok := value.(string)
		if !ok {
			continue
		}
		if filePath == "" {
			continue
		}
		filePaths = append(filePaths, filePath)
	}

	sort.Strings(filePaths)
	return filePaths, nil
}

func buildPOCCategoryPrefixRegex(category string) string {
	return "^" + regexp.QuoteMeta(category) + "(?:/|$)"
}

func replacePOCFilePathCategoryPrefix(filePath, oldCategory, newCategory string) string {
	if filePath == oldCategory {
		return newCategory
	}

	prefix := oldCategory + "/"
	if !strings.HasPrefix(filePath, prefix) {
		return filePath
	}

	suffix := strings.TrimPrefix(filePath, oldCategory)
	return strings.TrimPrefix(newCategory+suffix, "/")
}

func removePOCFilePathCategoryPrefix(filePath, category string) string {
	if filePath == category {
		return ""
	}

	prefix := category + "/"
	if !strings.HasPrefix(filePath, prefix) {
		return filePath
	}

	return strings.TrimPrefix(strings.TrimPrefix(filePath, category), "/")
}

func (r *POCRepository) CountByCategoryPrefix(ctx context.Context, category string) (int64, error) {
	filter := bson.M{
		"file_path": bson.M{
			"$regex": buildPOCCategoryPrefixRegex(category),
		},
	}
	return r.Count(ctx, filter)
}

func (r *POCRepository) CountBySourceAndFilePathPrefix(ctx context.Context, source string, prefix string) (int64, error) {
	filter := bson.M{
		"source": source,
		"file_path": bson.M{
			"$regex": "^" + regexp.QuoteMeta(prefix),
		},
	}
	return r.Count(ctx, filter)
}

func (r *POCRepository) ListFilePathsBySourceAndFilePathPrefix(ctx context.Context, source string, prefix string) ([]string, error) {
	values, err := r.collection.Distinct(ctx, "file_path", bson.M{
		"source": source,
		"file_path": bson.M{
			"$regex": "^" + regexp.QuoteMeta(prefix),
		},
	})
	if err != nil {
		return nil, err
	}

	filePaths := make([]string, 0, len(values))
	for _, value := range values {
		filePath, ok := value.(string)
		if !ok {
			continue
		}
		filePath = strings.TrimSpace(filePath)
		if filePath == "" {
			continue
		}
		filePaths = append(filePaths, filePath)
	}

	sort.Strings(filePaths)
	return filePaths, nil
}

func (r *POCRepository) UpsertByTemplateIDOrFilePath(ctx context.Context, poc *model.POC) (bool, error) {
	now := time.Now()
	update := bson.M{
		"$set": bson.M{
			"template_id": poc.TemplateID,
			"info":        poc.Info,
			"raw_content": poc.RawContent,
			"source":      poc.Source,
			"file_path":   poc.FilePath,
			"updated_at":  now,
		},
		"$setOnInsert": bson.M{
			"created_at": now,
		},
	}

	updateExisting := func(id primitive.ObjectID) error {
		_, err := r.collection.UpdateOne(ctx, bson.M{"_id": id}, update)
		if err != nil {
			return err
		}
		return r.deleteDuplicateFilePathDocs(ctx, poc.FilePath, id)
	}

	doc, err := r.findPOCIdentity(ctx, bson.M{"template_id": poc.TemplateID})
	if err == nil {
		return false, updateExisting(doc.ID)
	}
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return false, err
	}

	if strings.TrimSpace(poc.FilePath) != "" {
		doc, err = r.findPOCIdentity(ctx, bson.M{"file_path": poc.FilePath})
		if err == nil {
			if err := updateExisting(doc.ID); err != nil {
				if mongo.IsDuplicateKeyError(err) {
					doc, findErr := r.findPOCIdentity(ctx, bson.M{"template_id": poc.TemplateID})
					if findErr != nil {
						return false, err
					}
					return false, updateExisting(doc.ID)
				}
				return false, err
			}
			return false, nil
		}
		if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
			return false, err
		}
	}

	poc.CreatedAt = now
	poc.UpdatedAt = now
	res, err := r.collection.InsertOne(ctx, poc)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			doc, findErr := r.findPOCIdentity(ctx, bson.M{"template_id": poc.TemplateID})
			if findErr != nil {
				return false, err
			}
			return false, updateExisting(doc.ID)
		}
		return false, err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		poc.ID = oid
	}
	return true, nil
}

type pocIdentityDoc struct {
	ID primitive.ObjectID `bson:"_id"`
}

func (r *POCRepository) findPOCIdentity(ctx context.Context, filter bson.M) (*pocIdentityDoc, error) {
	var doc pocIdentityDoc
	err := r.collection.FindOne(ctx, filter, options.FindOne().SetProjection(bson.M{"_id": 1})).Decode(&doc)
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (r *POCRepository) deleteDuplicateFilePathDocs(ctx context.Context, filePath string, keepID primitive.ObjectID) error {
	filePath = strings.TrimSpace(filePath)
	if filePath == "" || keepID.IsZero() {
		return nil
	}

	_, err := r.collection.DeleteMany(ctx, bson.M{
		"file_path": filePath,
		"_id":       bson.M{"$ne": keepID},
	})
	return err
}

func (r *POCRepository) RenameCategoryPrefix(ctx context.Context, oldCategory, newCategory string) (int64, error) {
	return r.rewriteFilePathsByCategoryPrefix(ctx, oldCategory, func(filePath string) string {
		return replacePOCFilePathCategoryPrefix(filePath, oldCategory, newCategory)
	})
}

func (r *POCRepository) RemoveCategoryPrefix(ctx context.Context, category string) (int64, error) {
	return r.rewriteFilePathsByCategoryPrefix(ctx, category, func(filePath string) string {
		return removePOCFilePathCategoryPrefix(filePath, category)
	})
}

func (r *POCRepository) rewriteFilePathsByCategoryPrefix(ctx context.Context, category string, rewrite func(filePath string) string) (int64, error) {
	filter := bson.M{
		"file_path": bson.M{
			"$regex": buildPOCCategoryPrefixRegex(category),
		},
	}

	cursor, err := r.collection.Find(ctx, filter, options.Find().SetProjection(bson.M{
		"_id":       1,
		"file_path": 1,
	}))
	if err != nil {
		return 0, err
	}
	defer cursor.Close(ctx)

	type pocPathDoc struct {
		ID       primitive.ObjectID `bson:"_id"`
		FilePath string             `bson:"file_path"`
	}

	const batchSize = 1000
	now := time.Now()
	models := make([]mongo.WriteModel, 0, batchSize)
	var modified int64

	flush := func() error {
		if len(models) == 0 {
			return nil
		}
		res, err := r.collection.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false))
		if err != nil {
			return err
		}
		modified += res.ModifiedCount
		models = models[:0]
		return nil
	}

	for cursor.Next(ctx) {
		var doc pocPathDoc
		if err := cursor.Decode(&doc); err != nil {
			return 0, err
		}

		newPath := rewrite(doc.FilePath)
		if newPath == doc.FilePath {
			continue
		}

		models = append(models, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": doc.ID}).
			SetUpdate(bson.M{
				"$set": bson.M{
					"file_path":  newPath,
					"updated_at": now,
				},
			}))

		if len(models) >= batchSize {
			if err := flush(); err != nil {
				return 0, err
			}
		}
	}

	if err := cursor.Err(); err != nil {
		return 0, err
	}

	if err := flush(); err != nil {
		return 0, err
	}

	return modified, nil
}
