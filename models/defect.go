package models

import "time"

type Defect struct {
	ID          string     `json:"id"`
	ProjectID   string     `json:"projectId"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      int        `json:"status"`
	Priority    int        `json:"priority"`
	CreatedBy   int        `json:"createdBy"`
	AssignedTo  *int       `json:"assignedTo,omitempty"`
	CreatedAt   *time.Time `json:"createdAt"`
}
