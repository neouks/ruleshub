package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type POCCategory struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Path      string             `bson:"path" json:"path"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}

func (c *POCCategory) SetID(id primitive.ObjectID) { c.ID = id }
func (c *POCCategory) GetID() primitive.ObjectID   { return c.ID }
func (c *POCCategory) SetCreatedAt(t time.Time)    { c.CreatedAt = t }
func (c *POCCategory) SetUpdatedAt(t time.Time)    { c.UpdatedAt = t }
