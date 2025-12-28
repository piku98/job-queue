package types

import (
	"sync"
)

type JobStatus int

const (
	Pending JobStatus = iota
	Executing
	Success
	Failure
)

type InMemoryJobState struct {
	*JobState
	Lock *sync.RWMutex
}
