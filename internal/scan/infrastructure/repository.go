package infrastructure

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"ruleshub/internal/repository"
	"ruleshub/internal/scan/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type TaskRepository struct {
	*repository.BaseRepository[*domain.Task]
	collection *mongo.Collection
}

func NewTaskRepository(db *repository.MongoDB) *TaskRepository {
	base := repository.NewBaseRepository[*domain.Task](db.DB, "scan_tasks")
	return &TaskRepository{
		BaseRepository: base,
		collection:     db.DB.Collection("scan_tasks"),
	}
}

func (r *TaskRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "status", Value: 1}, {Key: "updated_at", Value: -1}},
			Options: options.Index().SetName("idx_scan_task_status_updated_at"),
		},
		{
			Keys:    bson.D{{Key: "created_at", Value: -1}},
			Options: options.Index().SetName("idx_scan_task_created_at"),
		},
		{
			Keys:    bson.D{{Key: "name", Value: "text"}, {Key: "targets", Value: "text"}},
			Options: options.Index().SetName("idx_scan_task_text"),
		},
	})
	return err
}

func (r *TaskRepository) Find(ctx context.Context, f domain.TaskFilter) ([]*domain.Task, int64, error) {
	filter := bson.M{}
	if f.Status != "" {
		filter["status"] = f.Status
	}

	keyword := strings.TrimSpace(f.Keyword)
	if keyword != "" {
		escaped := regexp.QuoteMeta(keyword)
		filter["$or"] = []bson.M{
			{"name": bson.M{"$regex": escaped, "$options": "i"}},
			{"targets": bson.M{"$regex": escaped, "$options": "i"}},
			{"workflow.steps.name": bson.M{"$regex": escaped, "$options": "i"}},
			{"workflow.steps.tool_name": bson.M{"$regex": escaped, "$options": "i"}},
			{"error": bson.M{"$regex": escaped, "$options": "i"}},
		}
	}

	total, err := r.Count(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	page := f.Page
	if page < 1 {
		page = 1
	}
	pageSize := f.PageSize
	if pageSize < 1 {
		pageSize = 10
	}
	opts := options.Find().
		SetLimit(pageSize).
		SetSkip((page - 1) * pageSize).
		SetSort(bson.D{{Key: "created_at", Value: -1}})

	items, err := r.ListWithOpts(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *TaskRepository) ClaimPending(ctx context.Context, id string) (*domain.Task, bool, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, false, err
	}

	now := time.Now()
	update := bson.M{
		"$set": bson.M{
			"status":     domain.TaskStatusRunning,
			"started_at": now,
			"updated_at": now,
		},
		"$unset": bson.M{"error": ""},
	}

	var task domain.Task
	err = r.collection.FindOneAndUpdate(
		ctx,
		bson.M{"_id": oid, "status": domain.TaskStatusPending},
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

func (r *TaskRepository) UpdateStep(ctx context.Context, taskID primitive.ObjectID, step domain.WorkflowStep, summary domain.ResultSummary, status domain.TaskStatus, taskError string, endedAt *time.Time) error {
	set := bson.M{
		"workflow.steps.$": step,
		"summary":          summary,
		"status":           status,
		"updated_at":       time.Now(),
	}
	if taskError != "" {
		set["error"] = taskError
	}
	if endedAt != nil {
		set["ended_at"] = endedAt
	}
	_, err := r.collection.UpdateOne(ctx, bson.M{
		"_id":               taskID,
		"workflow.steps.id": step.ID,
	}, bson.M{"$set": set})
	return err
}

func (r *TaskRepository) Finish(ctx context.Context, task *domain.Task) error {
	if task == nil {
		return nil
	}
	now := time.Now()
	task.EndedAt = &now
	task.UpdatedAt = now
	return r.Update(ctx, task)
}

type ToolRepository struct {
	*repository.BaseRepository[*domain.ToolDefinition]
	collection *mongo.Collection
}

func NewToolRepository(db *repository.MongoDB) *ToolRepository {
	base := repository.NewBaseRepository[*domain.ToolDefinition](db.DB, "scan_tools")
	return &ToolRepository{
		BaseRepository: base,
		collection:     db.DB.Collection("scan_tools"),
	}
}

func (r *ToolRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "name", Value: 1}},
			Options: options.Index().SetName("idx_scan_tool_name").SetUnique(true),
		},
		{
			Keys:    bson.D{{Key: "type", Value: 1}, {Key: "status", Value: 1}},
			Options: options.Index().SetName("idx_scan_tool_type_status"),
		},
	})
	return err
}

func (r *ToolRepository) UpsertDefaults(ctx context.Context, tools []*domain.ToolDefinition) error {
	now := time.Now()
	for _, tool := range tools {
		if tool == nil {
			continue
		}
		tool.UpdatedAt = now
		update := bson.M{
			"$set": bson.M{
				"display_name": tool.DisplayName,
				"type":         tool.Type,
				"command":      tool.Command,
				"args":         tool.Args,
				"version":      tool.Version,
				"description":  tool.Description,
				"options":      tool.Options,
				"updated_at":   now,
			},
			"$setOnInsert": bson.M{
				"name":       tool.Name,
				"status":     tool.Status,
				"created_at": now,
			},
		}
		if _, err := r.collection.UpdateOne(ctx, bson.M{"name": tool.Name}, update, options.Update().SetUpsert(true)); err != nil {
			return err
		}
	}
	return nil
}

func (r *ToolRepository) Upsert(ctx context.Context, tool *domain.ToolDefinition) (*domain.ToolDefinition, error) {
	if tool == nil {
		return nil, errors.New("tool is required")
	}
	now := time.Now()
	if tool.Status == "" {
		tool.Status = domain.ToolStatusEnabled
	}
	update := bson.M{
		"$set": bson.M{
			"display_name": tool.DisplayName,
			"type":         tool.Type,
			"status":       tool.Status,
			"command":      tool.Command,
			"args":         tool.Args,
			"version":      tool.Version,
			"description":  tool.Description,
			"options":      tool.Options,
			"updated_at":   now,
		},
		"$setOnInsert": bson.M{
			"name":       tool.Name,
			"created_at": now,
		},
	}
	var saved domain.ToolDefinition
	err := r.collection.FindOneAndUpdate(
		ctx,
		bson.M{"name": tool.Name},
		update,
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After),
	).Decode(&saved)
	if err != nil {
		return nil, err
	}
	return &saved, nil
}

func (r *ToolRepository) List(ctx context.Context, status domain.ToolStatus) ([]*domain.ToolDefinition, error) {
	filter := bson.M{}
	if status != "" {
		filter["status"] = status
	}
	opts := options.Find().SetSort(bson.D{{Key: "type", Value: 1}, {Key: "name", Value: 1}})
	return r.ListWithOpts(ctx, filter, opts)
}

func (r *ToolRepository) FindByName(ctx context.Context, name string) (*domain.ToolDefinition, error) {
	var tool domain.ToolDefinition
	err := r.collection.FindOne(ctx, bson.M{"name": strings.TrimSpace(name)}).Decode(&tool)
	if err != nil {
		return nil, err
	}
	return &tool, nil
}

func (r *ToolRepository) UpdateStatus(ctx context.Context, name string, status domain.ToolStatus) (*domain.ToolDefinition, error) {
	now := time.Now()
	var tool domain.ToolDefinition
	err := r.collection.FindOneAndUpdate(
		ctx,
		bson.M{"name": strings.TrimSpace(name)},
		bson.M{"$set": bson.M{"status": status, "updated_at": now}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&tool)
	if err != nil {
		return nil, err
	}
	return &tool, nil
}
