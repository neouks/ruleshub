package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
)

type TaskType string

const (
	TaskTypePOC         TaskType = "poc"
	TaskTypeFingerprint TaskType = "fingerprint"
)

type Task struct {
	ID     primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Type   TaskType           `bson:"type" json:"type"`
	Target string             `bson:"target" json:"target"`
	// RuleID stores the ID of the POC or Fingerprint used
	RuleID    string     `bson:"rule_id" json:"rule_id"`
	Status    TaskStatus `bson:"status" json:"status"`
	Result    string     `bson:"result" json:"result"`
	Error     string     `bson:"error,omitempty" json:"error,omitempty"`
	CreatedAt time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time  `bson:"updated_at" json:"updated_at"`
}

// Implement BaseModel interface
func (t *Task) SetID(id primitive.ObjectID) { t.ID = id }
func (t *Task) GetID() primitive.ObjectID   { return t.ID }
func (t *Task) SetCreatedAt(tm time.Time)   { t.CreatedAt = tm }
func (t *Task) SetUpdatedAt(tm time.Time)   { t.UpdatedAt = tm }

type TaskFilter struct {
	Status   TaskStatus
	Keyword  string
	Page     int64
	PageSize int64
}
