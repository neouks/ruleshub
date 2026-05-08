package repository

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"ruleshub/internal/model"
)

type TaskRepository struct {
	*BaseRepository[*model.Task]
}

func NewTaskRepository(db *MongoDB) *TaskRepository {
	return &TaskRepository{
		BaseRepository: NewBaseRepository[*model.Task](db.DB, "tasks"),
	}
}

func (r *TaskRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "status", Value: 1}, {Key: "updated_at", Value: -1}},
			Options: options.Index().SetName("idx_task_status_updated_at"),
		},
		{
			Keys:    bson.D{{Key: "created_at", Value: -1}},
			Options: options.Index().SetName("idx_task_created_at"),
		},
	})
	return err
}

func (r *TaskRepository) Find(ctx context.Context, f model.TaskFilter) ([]*model.Task, int64, error) {
	filter := bson.M{}
	if f.Status != "" {
		filter["status"] = f.Status
	}

	keyword := strings.TrimSpace(f.Keyword)
	if keyword != "" {
		escaped := regexp.QuoteMeta(keyword)
		filter["$or"] = []bson.M{
			{"target": bson.M{"$regex": escaped, "$options": "i"}},
			{"rule_id": bson.M{"$regex": escaped, "$options": "i"}},
			{"type": bson.M{"$regex": escaped, "$options": "i"}},
			{"result": bson.M{"$regex": escaped, "$options": "i"}},
			{"error": bson.M{"$regex": escaped, "$options": "i"}},
		}
	}

	total, err := r.Count(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	skip := (f.Page - 1) * f.PageSize
	opts := options.Find().
		SetLimit(f.PageSize).
		SetSkip(skip).
		SetSort(bson.D{{Key: "created_at", Value: -1}})

	tasks, err := r.ListWithOpts(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	return tasks, total, nil
}

func (r *TaskRepository) ClaimPending(ctx context.Context, id string) (*model.Task, bool, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, false, err
	}

	now := time.Now()
	update := bson.M{
		"$set": bson.M{
			"status":     model.TaskStatusRunning,
			"updated_at": now,
		},
		"$unset": bson.M{
			"error":  "",
			"result": "",
		},
	}

	var task model.Task
	err = r.collection.FindOneAndUpdate(
		ctx,
		bson.M{
			"_id":    oid,
			"status": model.TaskStatusPending,
		},
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&task)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &task, true, nil
}

func (r *TaskRepository) ResetRunningToPending(ctx context.Context, ids []string, reason string) (int64, error) {
	oids := make([]primitive.ObjectID, 0, len(ids))
	for _, id := range ids {
		oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(id))
		if err != nil {
			continue
		}
		oids = append(oids, oid)
	}
	if len(oids) == 0 {
		return 0, nil
	}

	now := time.Now()
	res, err := r.collection.UpdateMany(ctx, bson.M{
		"_id": bson.M{
			"$in": oids,
		},
		"status": model.TaskStatusRunning,
	}, bson.M{
		"$set": bson.M{
			"status":     model.TaskStatusPending,
			"error":      strings.TrimSpace(reason),
			"updated_at": now,
		},
	})
	if err != nil {
		return 0, err
	}
	return res.ModifiedCount, nil
}

func (r *TaskRepository) FailStaleRunning(ctx context.Context, staleBefore time.Time, reason string) (int64, error) {
	now := time.Now()
	res, err := r.collection.UpdateMany(ctx, bson.M{
		"status": model.TaskStatusRunning,
		"updated_at": bson.M{
			"$lt": staleBefore,
		},
	}, bson.M{
		"$set": bson.M{
			"status":     model.TaskStatusFailed,
			"error":      strings.TrimSpace(reason),
			"updated_at": now,
		},
	})
	if err != nil {
		return 0, err
	}
	return res.ModifiedCount, nil
}
