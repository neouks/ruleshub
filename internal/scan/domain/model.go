package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ToolType string

const (
	ToolTypeFingerprint ToolType = "fingerprint"
	ToolTypeDirectory   ToolType = "directory"
	ToolTypePOC         ToolType = "poc"
	ToolTypeCommand     ToolType = "command"
)

type ToolStatus string

const (
	ToolStatusEnabled  ToolStatus = "enabled"
	ToolStatusDisabled ToolStatus = "disabled"
	ToolStatusUnloaded ToolStatus = "unloaded"
)

type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
	TaskStatusStopped   TaskStatus = "stopped"
)

type StepStatus string

const (
	StepStatusPending   StepStatus = "pending"
	StepStatusRunning   StepStatus = "running"
	StepStatusCompleted StepStatus = "completed"
	StepStatusFailed    StepStatus = "failed"
	StepStatusSkipped   StepStatus = "skipped"
)

type ResultKind string

const (
	ResultKindAsset       ResultKind = "asset"
	ResultKindFingerprint ResultKind = "fingerprint"
	ResultKindPOC         ResultKind = "poc"
	ResultKindDirectory   ResultKind = "directory"
	ResultKindRaw         ResultKind = "raw"
)

type ToolDefinition struct {
	ID          primitive.ObjectID     `bson:"_id,omitempty" json:"id"`
	Name        string                 `bson:"name" json:"name"`
	DisplayName string                 `bson:"display_name" json:"display_name"`
	Type        ToolType               `bson:"type" json:"type"`
	Status      ToolStatus             `bson:"status" json:"status"`
	Command     string                 `bson:"command,omitempty" json:"command,omitempty"`
	Args        []string               `bson:"args,omitempty" json:"args,omitempty"`
	Version     string                 `bson:"version,omitempty" json:"version,omitempty"`
	Description string                 `bson:"description,omitempty" json:"description,omitempty"`
	Options     []ToolOptionDefinition `bson:"options,omitempty" json:"options,omitempty"`
	CreatedAt   time.Time              `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time              `bson:"updated_at" json:"updated_at"`
}

func (t *ToolDefinition) SetID(id primitive.ObjectID) { t.ID = id }
func (t *ToolDefinition) GetID() primitive.ObjectID   { return t.ID }
func (t *ToolDefinition) SetCreatedAt(tm time.Time)   { t.CreatedAt = tm }
func (t *ToolDefinition) SetUpdatedAt(tm time.Time)   { t.UpdatedAt = tm }

type ToolOptionDefinition struct {
	Key         string      `bson:"key" json:"key"`
	Label       string      `bson:"label" json:"label"`
	Type        string      `bson:"type" json:"type"`
	Default     interface{} `bson:"default,omitempty" json:"default,omitempty"`
	Required    bool        `bson:"required" json:"required"`
	Dictionary  bool        `bson:"dictionary" json:"dictionary"`
	Description string      `bson:"description,omitempty" json:"description,omitempty"`
}

type Task struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name      string             `bson:"name" json:"name"`
	Targets   []string           `bson:"targets" json:"targets"`
	Status    TaskStatus         `bson:"status" json:"status"`
	Workflow  Workflow           `bson:"workflow" json:"workflow"`
	Summary   ResultSummary      `bson:"summary" json:"summary"`
	Error     string             `bson:"error,omitempty" json:"error,omitempty"`
	StartedAt *time.Time         `bson:"started_at,omitempty" json:"started_at,omitempty"`
	EndedAt   *time.Time         `bson:"ended_at,omitempty" json:"ended_at,omitempty"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}

func (t *Task) SetID(id primitive.ObjectID) { t.ID = id }
func (t *Task) GetID() primitive.ObjectID   { return t.ID }
func (t *Task) SetCreatedAt(tm time.Time)   { t.CreatedAt = tm }
func (t *Task) SetUpdatedAt(tm time.Time)   { t.UpdatedAt = tm }

type Workflow struct {
	Mode  string         `bson:"mode" json:"mode"`
	Steps []WorkflowStep `bson:"steps" json:"steps"`
}

type WorkflowStep struct {
	ID        string                 `bson:"id" json:"id"`
	Name      string                 `bson:"name" json:"name"`
	ToolName  string                 `bson:"tool_name" json:"tool_name"`
	ToolType  ToolType               `bson:"tool_type" json:"tool_type"`
	Enabled   bool                   `bson:"enabled" json:"enabled"`
	InputFrom []string               `bson:"input_from,omitempty" json:"input_from,omitempty"`
	Options   map[string]interface{} `bson:"options,omitempty" json:"options,omitempty"`
	Status    StepStatus             `bson:"status" json:"status"`
	Input     []string               `bson:"input,omitempty" json:"input,omitempty"`
	Output    []ScanFinding          `bson:"output,omitempty" json:"output,omitempty"`
	Error     string                 `bson:"error,omitempty" json:"error,omitempty"`
	StartedAt *time.Time             `bson:"started_at,omitempty" json:"started_at,omitempty"`
	EndedAt   *time.Time             `bson:"ended_at,omitempty" json:"ended_at,omitempty"`
}

type ScanFinding struct {
	Kind      ResultKind             `bson:"kind" json:"kind"`
	Target    string                 `bson:"target" json:"target"`
	Title     string                 `bson:"title" json:"title"`
	Severity  string                 `bson:"severity,omitempty" json:"severity,omitempty"`
	Source    string                 `bson:"source,omitempty" json:"source,omitempty"`
	Evidence  string                 `bson:"evidence,omitempty" json:"evidence,omitempty"`
	Metadata  map[string]interface{} `bson:"metadata,omitempty" json:"metadata,omitempty"`
	CreatedAt time.Time              `bson:"created_at" json:"created_at"`
}

type ResultSummary struct {
	Targets       int `bson:"targets" json:"targets"`
	Assets        int `bson:"assets" json:"assets"`
	Fingerprints  int `bson:"fingerprints" json:"fingerprints"`
	Directories   int `bson:"directories" json:"directories"`
	POCMatches    int `bson:"poc_matches" json:"poc_matches"`
	RawFindings   int `bson:"raw_findings" json:"raw_findings"`
	FailedSteps   int `bson:"failed_steps" json:"failed_steps"`
	FinishedSteps int `bson:"finished_steps" json:"finished_steps"`
	TotalSteps    int `bson:"total_steps" json:"total_steps"`
}

type TaskFilter struct {
	Status   TaskStatus
	Keyword  string
	Page     int64
	PageSize int64
}

type CreateTaskInput struct {
	Name     string          `json:"name"`
	Targets  []string        `json:"targets"`
	Workflow WorkflowRequest `json:"workflow"`
}

type WorkflowRequest struct {
	Mode  string                `json:"mode"`
	Steps []WorkflowStepRequest `json:"steps"`
}

type WorkflowStepRequest struct {
	ID        string                 `json:"id"`
	ToolName  string                 `json:"tool_name"`
	Enabled   *bool                  `json:"enabled,omitempty"`
	InputFrom []string               `json:"input_from,omitempty"`
	Options   map[string]interface{} `json:"options,omitempty"`
}

type CreateToolInput struct {
	Name        string                 `json:"name"`
	DisplayName string                 `json:"display_name"`
	Type        ToolType               `json:"type"`
	Status      ToolStatus             `json:"status"`
	Command     string                 `json:"command"`
	Args        []string               `json:"args"`
	Version     string                 `json:"version"`
	Description string                 `json:"description"`
	Options     []ToolOptionDefinition `json:"options"`
}
