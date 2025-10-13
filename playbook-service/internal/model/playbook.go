package model

import "time"

// Status values: draft, archived, active
type PlaybookStatus string

const (
	StatusDraft    PlaybookStatus = "draft"
	StatusArchived PlaybookStatus = "archived"
	StatusActive   PlaybookStatus = "active"
)

type Playbook struct {
	ID          string         `json:"id" bson:"_id"`
	Name        string         `json:"name" bson:"name"`
	Description string         `json:"description" bson:"description"`
	Category    string         `json:"category" bson:"category"`
	Version     string         `json:"version" bson:"version"`
	Status      PlaybookStatus `json:"status" bson:"status"`
	CreatedAt   time.Time      `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at" bson:"updated_at"`
	Tags        []string       `json:"tags" bson:"tags"`
	Deleted     bool           `json:"deleted" bson:"deleted"`
}

// PlaybookTrigger and ExecutionHistory are defined for completeness
type PlaybookTrigger struct {
	ID          string                 `json:"id" bson:"_id"`
	PlaybookID  string                 `json:"playbook_id" bson:"playbook_id"`
	TriggerType string                 `json:"trigger_type" bson:"trigger_type"`
	Condition   map[string]interface{} `json:"condition" bson:"condition"`
	Deleted     bool                   `json:"deleted" bson:"deleted"`
}
