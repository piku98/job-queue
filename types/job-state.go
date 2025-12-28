package types

import "time"

type JobState struct {
	JobId       string
	JobName     string
	JobStatus   JobStatus
	JobMetadata map[string]interface{}
	Eta         time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Retries     int
	MaxRetries  int
}
