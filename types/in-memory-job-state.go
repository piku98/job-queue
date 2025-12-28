package types

import (
	"github.com/piku98/timedlock"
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
	Lock *timedlock.TimedLock
}
