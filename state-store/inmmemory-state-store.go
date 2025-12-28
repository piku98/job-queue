package state_store

import (
	"context"
	"errors"
	"job-queue/types"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
)

// This does not support parallel operations for now, there is locking for every operation.
// TODO: Will have to think what can I do about it.

type InMemoryStateStore struct {
	jobStates []*types.InMemoryJobState
	lock      *sync.RWMutex
}

func NewInMemoryStateStore() *InMemoryStateStore {
	return &InMemoryStateStore{
		jobStates: make([]*types.InMemoryJobState, 0),
		lock:      &sync.RWMutex{},
	}

}

func (s *InMemoryStateStore) getInMemoryJobStateById(id string) (*types.InMemoryJobState, error) {
	s.lock.RLock()
	defer s.lock.RUnlock()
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
		Lock:     &sync.RWMutex{},
	}

	s.lock.Lock()
	defer s.lock.Unlock()
	s.jobStates = append(s.jobStates, inMemoryJobState)
	return nil
}

func (s *InMemoryStateStore) UpdateJobState(ctx context.Context, jobState types.JobState) error {
	inMemoryJobState, err := s.getInMemoryJobStateById(jobState.JobId)
	if err != nil {
		return err
	}
	inMemoryJobState.Lock.Lock()
	defer inMemoryJobState.Lock.Unlock()
	inMemoryJobState.JobState = &jobState
	return nil
}

func (s *InMemoryStateStore) DeleteJobState(ctx context.Context, id string) error {
	s.lock.Lock()
	defer s.lock.Unlock()

	s.jobStates = slices.DeleteFunc(s.jobStates, func(jobState *types.InMemoryJobState) bool {
		return jobState.JobId == id
	})
	return nil
}

func (s *InMemoryStateStore) GetJobStatesByStatus(ctx context.Context, status types.JobStatus) ([]*types.JobState, error) {
	s.lock.RLock()
	defer s.lock.RUnlock()
	jobStates := make([]*types.JobState, 0)
	for _, jobState := range s.jobStates {
		if jobState.JobStatus == status {
			jobStates = append(jobStates, jobState.JobState)
		}
	}
	return jobStates, nil
}
