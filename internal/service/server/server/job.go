package server

import "time"

type JobState string

const (
	JobStatePending   JobState = "pending"
	JobStateRunning   JobState = "running"
	JobStateCompleted JobState = "completed"
	JobStateFailed    JobState = "failed"
)

func (s JobState) String() string {
	return string(s)
}

type Job struct {
	ID         string
	ProjectID  string
	ResourceID string
	State      JobState
	// Error is only set if State is JobStateFailed.
	Error     *JobError
	CreatedAt time.Time
	UpdatedAt time.Time
}

type JobError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}
