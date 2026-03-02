package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type POCShare struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	POCID     primitive.ObjectID `bson:"poc_id" json:"poc_id"`
	Token     string             `bson:"token" json:"token"`
	ExpiresAt time.Time          `bson:"expires_at" json:"expires_at"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}

func (s *POCShare) SetID(id primitive.ObjectID) { s.ID = id }
func (s *POCShare) GetID() primitive.ObjectID   { return s.ID }
func (s *POCShare) SetCreatedAt(t time.Time)    { s.CreatedAt = t }
func (s *POCShare) SetUpdatedAt(t time.Time)    { s.UpdatedAt = t }
