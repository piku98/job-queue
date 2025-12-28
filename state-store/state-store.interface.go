package state_store

import (
	"context"
	"job-queue/types"
	"time"
)

type StateStore interface {
	GetJobStateById(ctx context.Context, id string) (*types.InMemoryJobState, error)
	CreateJobState(
		ctx context.Context,
		jobName string,
		jobMetadata map[string]interface{},
		eta time.Time,
		maxRetries int,
	) error
	UpdateJobState(ctx context.Context, jobState *types.InMemoryJobState) error
	DeleteJobState(ctx context.Context, id string) error
	GetJobStatesByStatus(ctx context.Context, status string) ([]*types.InMemoryJobState, error)
}
