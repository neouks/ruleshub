package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// BaseModel defines the common fields expected by BaseRepository
type BaseModel interface {
	SetID(id primitive.ObjectID)
	GetID() primitive.ObjectID
	SetCreatedAt(t time.Time)
	SetUpdatedAt(t time.Time)
}

// BaseRepository is a generic repository implementation
type BaseRepository[T BaseModel] struct {
	collection *mongo.Collection
}

// NewBaseRepository creates a new BaseRepository
func NewBaseRepository[T BaseModel](db *mongo.Database, collectionName string) *BaseRepository[T] {
	return &BaseRepository[T]{
		collection: db.Collection(collectionName),
	}
}

func (r *BaseRepository[T]) EnsureIndex(ctx context.Context, keys bson.D, unique bool) error {
	_, err := r.collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    keys,
		Options: options.Index().SetUnique(unique),
	})
	return err
}

func (r *BaseRepository[T]) Create(ctx context.Context, entity T) error {
	entity.SetCreatedAt(time.Now())
	entity.SetUpdatedAt(time.Now())
	res, err := r.collection.InsertOne(ctx, entity)
	if err != nil {
		return err
	}
	entity.SetID(res.InsertedID.(primitive.ObjectID))
	return nil
}

func (r *BaseRepository[T]) FindByID(ctx context.Context, id string) (T, error) {
	var entity T
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return entity, err
	}
	err = r.collection.FindOne(ctx, bson.M{"_id": oid}).Decode(&entity)
	return entity, err
}

func (r *BaseRepository[T]) Update(ctx context.Context, entity T) error {
	entity.SetUpdatedAt(time.Now())
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": entity.GetID()}, entity)
	return err
}

func (r *BaseRepository[T]) Delete(ctx context.Context, id string) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	res, err := r.collection.DeleteOne(ctx, bson.M{"_id": oid})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}

func (r *BaseRepository[T]) Count(ctx context.Context, filter bson.M) (int64, error) {
	return r.collection.CountDocuments(ctx, filter)
}

func (r *BaseRepository[T]) List(ctx context.Context, filter bson.M, limit, skip int64) ([]T, error) {
	opts := options.Find().SetLimit(limit).SetSkip(skip)
	return r.ListWithOpts(ctx, filter, opts)
}

func (r *BaseRepository[T]) ListWithOpts(ctx context.Context, filter bson.M, opts ...*options.FindOptions) ([]T, error) {
	cursor, err := r.collection.Find(ctx, filter, opts...)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []T
	for cursor.Next(ctx) {
		var entity T
		// We need to create a new instance of T effectively,
		// but since T is an interface constraint on pointer receivers typically,
		// reflection or specific allocation logic might be needed if T was just a struct.
		// However, standard Go generics unmarshal works well if T is a pointer to struct.
		if err := cursor.Decode(&entity); err != nil {
			return nil, err
		}
		results = append(results, entity)
	}
	return results, nil
}
