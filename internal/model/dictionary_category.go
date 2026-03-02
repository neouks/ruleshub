package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type DictionaryCategory struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name      string             `bson:"name" json:"name"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}

func (c *DictionaryCategory) SetID(id primitive.ObjectID) { c.ID = id }
func (c *DictionaryCategory) GetID() primitive.ObjectID   { return c.ID }
func (c *DictionaryCategory) SetCreatedAt(t time.Time)    { c.CreatedAt = t }
func (c *DictionaryCategory) SetUpdatedAt(t time.Time)    { c.UpdatedAt = t }
