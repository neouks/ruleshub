package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Dictionary struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name        string             `bson:"name" json:"name"`
	Type        string             `bson:"type" json:"type"`
	Category    string             `bson:"category,omitempty" json:"category,omitempty"`
	Content     []string           `bson:"content" json:"content"`
	ContentText string             `bson:"content_text,omitempty" json:"content_text,omitempty"`
	Count       int                `bson:"count" json:"count"`
	Description string             `bson:"description" json:"description"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updated_at"`
}

func (d *Dictionary) SetID(id primitive.ObjectID) { d.ID = id }
func (d *Dictionary) GetID() primitive.ObjectID   { return d.ID }
func (d *Dictionary) SetCreatedAt(t time.Time)    { d.CreatedAt = t }
func (d *Dictionary) SetUpdatedAt(t time.Time)    { d.UpdatedAt = t }
