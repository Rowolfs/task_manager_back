package models

import "time"

type Project struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Deadline  *time.Time `json:"deadline,omitempty"`
	Status    int        `json:"status"`
	Priority  int        `json:"priority"`
	CreatedBy int        `json:"createdBy"`
}
