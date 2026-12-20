package domain

import (
	"encoding/json"
	"time"
	"uuid"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusDead      Status = "dead"
)

func (s Status) Valid() bool {
	switch s {
	case StatusPending, StatusRunning, StatusCompleted, StatusFailed, StatusDead:
		return true
	default:
		return false
	}
}

type Task struct {
	ID             uuid.UUID
	Type           string
	Payload        json.RawMessage
	Status         Status
	IdempotencyKey *string
	Attempts       int
	MaxAttempts    int
	RunAt          time.Time
	LockedUntil    *time.Time
	LastError      *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
