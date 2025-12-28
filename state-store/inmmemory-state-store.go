package state_store

import (
	"context"
	"errors"
	"job-queue/types"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/piku98/timedlock"
)

type InMemoryStateStore struct {
	jobStates []*types.InMemoryJobState
	lock      *timedlock.TimedLock
}

func NewInMemoryStateStore() *InMemoryStateStore {
	return &InMemoryStateStore{
		jobStates: make([]*types.InMemoryJobState, 0),
		lock:      timedlock.New(),
	}

}

func (s *InMemoryStateStore) getInMemoryJobStateById(id string) (*types.InMemoryJobState, error) {
	for _, jobState := range s.jobStates {
		if jobState.JobId == id {
			return jobState, nil
		}
	}
	return nil, errors.New("job state not found")
}

func (s *InMemoryStateStore) GetJobStateById(ctx context.Context, id string) (*types.JobState, error) {
	inMemoryJobState, err := s.getInMemoryJobStateById(id)
	if err != nil {
		return nil, err
	}
	return inMemoryJobState.JobState, nil
}

func (s *InMemoryStateStore) CreateJobState(
	ctx context.Context,
	jobName string,
	jobMetadata map[string]interface{},
	eta time.Time,
	maxRetries int,
) error {

	jobState := &types.JobState{
		JobId:       uuid.New().String(),
		JobName:     jobName,
		JobMetadata: jobMetadata,
		Eta:         eta,
		MaxRetries:  maxRetries,
	}
	inMemoryJobState := &types.InMemoryJobState{
		JobState: jobState,
		Lock:     timedlock.New(),
	}
	inMemoryJobState.Lock.LockWithAutoRelease(ctx, time.Duration(10*time.Second), nil)
	defer inMemoryJobState.Lock.Unlock()
	s.jobStates = append(s.jobStates, inMemoryJobState)
	return nil
}

func (s *InMemoryStateStore) UpdateJobState(ctx context.Context, jobState types.JobState) error {
	inMemoryJobState, err := s.getInMemoryJobStateById(jobState.JobId)
	if err != nil {
		return err
	}
	inMemoryJobState.Lock.LockWithAutoRelease(ctx, time.Duration(5*time.Second), nil)
	defer inMemoryJobState.Lock.Unlock()
	inMemoryJobState.JobState = &jobState
	return nil
}

func (s *InMemoryStateStore) DeleteJobState(ctx context.Context, id string) error {
	inMemoryJobState, err := s.getInMemoryJobStateById(id)
	if err != nil {
		return err
	}
	inMemoryJobState.Lock.LockWithAutoRelease(ctx, time.Duration(5*time.Second), nil)
	s.lock.Lock(ctx, time.Duration(5*time.Second))
	defer s.lock.Unlock()
	slices.DeleteFunc(s.jobStates, func(jobState *types.InMemoryJobState) bool {
		return jobState.JobId == inMemoryJobState.JobId
	})
	return nil
}

func (s *InMemoryStateStore) GetJobStatesByStatus(ctx context.Context, status types.JobStatus) ([]*types.JobState, error) {
	jobStates := make([]*types.JobState, 0)
	for _, jobState := range s.jobStates {
		if jobState.JobStatus == status {
			jobStates = append(jobStates, jobState.JobState)
		}
	}
	return jobStates, nil
}
