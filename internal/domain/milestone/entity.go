package milestone

import (
	"time"
)

type Actor struct {
	UserID     string
	CanListAny bool
}

type Observation struct {
	ChildID     string    `json:"child_id"`
	MilestoneID string    `json:"milestone_id"`
	Status      string    `json:"status"`
	CreatedBy   string    `json:"created_by"`
	UpdatedBy   string    `json:"updated_by"`
	UpdatedAt   time.Time `json:"updated_at"`
}
