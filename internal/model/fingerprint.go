package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Fingerprint struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name      string             `bson:"name" json:"name"`
	DSL       []string           `bson:"dsl" json:"dsl"`
	Tags      []string           `bson:"tags" json:"tags"`
	Path      []string           `bson:"path" json:"path"`
	Condition string             `bson:"condition,omitempty" json:"condition,omitempty"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}

func (f *Fingerprint) SetID(id primitive.ObjectID) { f.ID = id }
func (f *Fingerprint) GetID() primitive.ObjectID   { return f.ID }
func (f *Fingerprint) SetCreatedAt(t time.Time)    { f.CreatedAt = t }
func (f *Fingerprint) SetUpdatedAt(t time.Time)    { f.UpdatedAt = t }

type FingerprintFilter struct {
	Keyword   string
	Page      int64
	PageSize  int64
	SortField string
	SortOrder int
}
