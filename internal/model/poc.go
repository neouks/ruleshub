package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type POC struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	TemplateID string             `bson:"template_id" json:"template_id"`
	Info       POCInfo            `bson:"info" json:"info"`
	RawContent string             `bson:"raw_content" json:"raw_content"`
	Source     string             `bson:"source" json:"source"`       // Custom source/category
	FilePath   string             `bson:"file_path" json:"file_path"` // Relative path including filename
	CreatedAt  time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt  time.Time          `bson:"updated_at" json:"updated_at"`
}

func (p *POC) SetID(id primitive.ObjectID) { p.ID = id }
func (p *POC) GetID() primitive.ObjectID   { return p.ID }
func (p *POC) SetCreatedAt(t time.Time)    { p.CreatedAt = t }
func (p *POC) SetUpdatedAt(t time.Time)    { p.UpdatedAt = t }

type POCInfo struct {
	Name        string   `bson:"name" json:"name"`
	Author      string   `bson:"author" json:"author"`
	Severity    string   `bson:"severity" json:"severity"`
	Description string   `bson:"description" json:"description"`
	Tags        []string `bson:"tags" json:"tags"`
	Reference   []string `bson:"reference" json:"reference"`
}

type POCFilter struct {
	Keyword    string
	Content    string
	Category   string
	Severities []string
	Tags       []string
	Source     string
	StartDate  string
	EndDate    string
	Page       int64
	PageSize   int64
	SortField  string
	SortOrder  int
}
