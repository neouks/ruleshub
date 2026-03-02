package repository

import (
	"context"
	"strings"

	"ruleshub/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type POCShareRepository struct {
	*BaseRepository[*model.POCShare]
}

func NewPOCShareRepository(db *MongoDB) *POCShareRepository {
	return &POCShareRepository{
		BaseRepository: NewBaseRepository[*model.POCShare](db.DB, "poc_shares"),
	}
}

func (r *POCShareRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "token", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("uniq_poc_share_token"),
		},
		{
			Keys:    bson.D{{Key: "expires_at", Value: 1}},
			Options: options.Index().SetExpireAfterSeconds(0).SetName("ttl_poc_share_expires_at"),
		},
		{
			Keys:    bson.D{{Key: "poc_id", Value: 1}},
			Options: options.Index().SetName("idx_poc_share_poc_id"),
		},
	})
	return err
}

func (r *POCShareRepository) FindByPOCIDAndToken(ctx context.Context, pocID, token string) (*model.POCShare, error) {
	token = strings.TrimSpace(token)
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(pocID))
	if err != nil {
		return nil, err
	}

	var share model.POCShare
	if err := r.collection.FindOne(ctx, bson.M{
		"poc_id": oid,
		"token":  token,
	}).Decode(&share); err != nil {
		return nil, err
	}
	return &share, nil
}
