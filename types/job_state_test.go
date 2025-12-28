package types

import (
	"sync"
	"testing"
	"time"
)

// TestJobStatusConstants tests that JobStatus constants are properly defined
func TestJobStatusConstants(t *testing.T) {
	tests := []struct {
		name     string
		status   JobStatus
		expected int
	}{
		{"Pending status", Pending, 0},
		{"Executing status", Executing, 1},
		{"Success status", Success, 2},
		{"Failure status", Failure, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if int(tt.status) != tt.expected {
				t.Errorf("Expected %s to be %d, got %d", tt.name, tt.expected, int(tt.status))
			}
		})
	}
}

// TestJobStatusOrdering tests that JobStatus enum values maintain proper ordering
func TestJobStatusOrdering(t *testing.T) {
	if Pending >= Executing {
		t.Error("Pending should be less than Executing")
	}
	if Executing >= Success {
		t.Error("Executing should be less than Success")
	}
	if Success >= Failure {
		t.Error("Success should be less than Failure")
	}
}

// TestJobStateCreation tests creating JobState instances
func TestJobStateCreation(t *testing.T) {
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	tests := []struct {
		name        string
		jobId       string
		jobName     string
		jobStatus   JobStatus
		jobMetadata map[string]interface{}
		eta         time.Time
		createdAt   time.Time
		updatedAt   time.Time
		retries     int
		maxRetries  int
	}{
		{
			name:        "Basic job state",
			jobId:       "job-1",
			jobName:     "test-job",
			jobStatus:   Pending,
			jobMetadata: map[string]interface{}{"key": "value"},
			eta:         eta,
			createdAt:   now,
			updatedAt:   now,
			retries:     0,
			maxRetries:  3,
		},
		{
			name:        "Job state with nil metadata",
			jobId:       "job-2",
			jobName:     "test-job-2",
			jobStatus:   Executing,
			jobMetadata: nil,
			eta:         eta,
			createdAt:   now,
			updatedAt:   now,
			retries:     1,
			maxRetries:  5,
		},
		{
			name:      "Job state with complex metadata",
			jobId:     "job-3",
			jobName:   "complex-job",
			jobStatus: Success,
			jobMetadata: map[string]interface{}{
				"user":     "test-user",
				"priority": 10,
				"tags":     []string{"urgent", "batch"},
			},
			eta:        eta,
			createdAt:  now,
			updatedAt:  now.Add(1 * time.Minute),
			retries:    2,
			maxRetries: 3,
		},
		{
			name:        "Failed job state",
			jobId:       "job-4",
			jobName:     "failed-job",
			jobStatus:   Failure,
			jobMetadata: map[string]interface{}{"error": "timeout"},
			eta:         eta,
			createdAt:   now,
			updatedAt:   now.Add(2 * time.Minute),
			retries:     3,
			maxRetries:  3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jobState := &JobState{
				JobId:       tt.jobId,
				JobName:     tt.jobName,
				JobStatus:   tt.jobStatus,
				JobMetadata: tt.jobMetadata,
				Eta:         tt.eta,
				CreatedAt:   tt.createdAt,
				UpdatedAt:   tt.updatedAt,
				Retries:     tt.retries,
				MaxRetries:  tt.maxRetries,
			}

			if jobState.JobId != tt.jobId {
				t.Errorf("Expected JobId %s, got %s", tt.jobId, jobState.JobId)
			}
			if jobState.JobName != tt.jobName {
				t.Errorf("Expected JobName %s, got %s", tt.jobName, jobState.JobName)
			}
			if jobState.JobStatus != tt.jobStatus {
				t.Errorf("Expected JobStatus %v, got %v", tt.jobStatus, jobState.JobStatus)
			}
			if jobState.Retries != tt.retries {
				t.Errorf("Expected Retries %d, got %d", tt.retries, jobState.Retries)
			}
			if jobState.MaxRetries != tt.maxRetries {
				t.Errorf("Expected MaxRetries %d, got %d", tt.maxRetries, jobState.MaxRetries)
			}
			if !jobState.Eta.Equal(tt.eta) {
				t.Errorf("Expected Eta %v, got %v", tt.eta, jobState.Eta)
			}
		})
	}
}

// TestJobStateZeroValues tests JobState with zero values
func TestJobStateZeroValues(t *testing.T) {
	jobState := &JobState{}

	if jobState.JobId != "" {
		t.Error("Expected empty JobId for zero value")
	}
	if jobState.JobStatus != Pending {
		t.Error("Expected Pending status for zero value")
	}
	if jobState.Retries != 0 {
		t.Error("Expected 0 retries for zero value")
	}
	if jobState.MaxRetries != 0 {
		t.Error("Expected 0 maxRetries for zero value")
	}
}

// TestInMemoryJobStateCreation tests creating InMemoryJobState instances
func TestInMemoryJobStateCreation(t *testing.T) {
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	tests := []struct {
		name     string
		jobState *JobState
		lock     *sync.RWMutex
	}{
		{
			name: "InMemoryJobState with lock",
			jobState: &JobState{
				JobId:       "job-1",
				JobName:     "test-job",
				JobStatus:   Pending,
				JobMetadata: map[string]interface{}{"key": "value"},
				Eta:         eta,
				CreatedAt:   now,
				UpdatedAt:   now,
				Retries:     0,
				MaxRetries:  3,
			},
			lock: &sync.RWMutex{},
		},
		{
			name: "InMemoryJobState with nil lock",
			jobState: &JobState{
				JobId:     "job-2",
				JobName:   "test-job-2",
				JobStatus: Executing,
			},
			lock: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inMemoryJobState := &InMemoryJobState{
				JobState: tt.jobState,
				Lock:     tt.lock,
			}

			if inMemoryJobState.JobState == nil {
				t.Error("Expected non-nil JobState")
			}
			if inMemoryJobState.JobState.JobId != tt.jobState.JobId {
				t.Errorf("Expected JobId %s, got %s", tt.jobState.JobId, inMemoryJobState.JobState.JobId)
			}
			if inMemoryJobState.Lock != tt.lock {
				t.Error("Expected Lock to match")
			}
		})
	}
}

// TestInMemoryJobStateEmbedding tests that JobState fields are accessible through embedding
func TestInMemoryJobStateEmbedding(t *testing.T) {
	now := time.Now()
	jobState := &JobState{
		JobId:     "embedded-job",
		JobName:   "embedded-test",
		JobStatus: Pending,
		CreatedAt: now,
	}

	inMemoryJobState := &InMemoryJobState{
		JobState: jobState,
		Lock:     &sync.RWMutex{},
	}

	// Test that embedded fields are accessible
	if inMemoryJobState.JobState.JobId != "embedded-job" {
		t.Error("Cannot access JobId through embedding")
	}
	if inMemoryJobState.JobState.JobName != "embedded-test" {
		t.Error("Cannot access JobName through embedding")
	}
	if inMemoryJobState.JobState.JobStatus != Pending {
		t.Error("Cannot access JobStatus through embedding")
	}
}

// TestJobStateMetadataModification tests modifying JobState metadata
func TestJobStateMetadataModification(t *testing.T) {
	jobState := &JobState{
		JobId:       "job-meta",
		JobName:     "metadata-test",
		JobMetadata: make(map[string]interface{}),
	}

	// Add metadata
	jobState.JobMetadata["key1"] = "value1"
	jobState.JobMetadata["key2"] = 42

	if len(jobState.JobMetadata) != 2 {
		t.Errorf("Expected 2 metadata items, got %d", len(jobState.JobMetadata))
	}
	if jobState.JobMetadata["key1"] != "value1" {
		t.Error("Metadata key1 not set correctly")
	}
	if jobState.JobMetadata["key2"] != 42 {
		t.Error("Metadata key2 not set correctly")
	}

	// Modify metadata
	jobState.JobMetadata["key1"] = "modified"
	if jobState.JobMetadata["key1"] != "modified" {
		t.Error("Metadata key1 not modified correctly")
	}

	// Delete metadata
	delete(jobState.JobMetadata, "key2")
	if len(jobState.JobMetadata) != 1 {
		t.Errorf("Expected 1 metadata item after deletion, got %d", len(jobState.JobMetadata))
	}
}

// TestJobStateRetryLogic tests retry-related fields
func TestJobStateRetryLogic(t *testing.T) {
	tests := []struct {
		name        string
		retries     int
		maxRetries  int
		shouldRetry bool
	}{
		{"No retries yet", 0, 3, true},
		{"One retry left", 2, 3, true},
		{"Max retries reached", 3, 3, false},
		{"Exceeded max retries", 4, 3, false},
		{"Unlimited retries", 100, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jobState := &JobState{
				JobId:      "retry-test",
				Retries:    tt.retries,
				MaxRetries: tt.maxRetries,
			}

			canRetry := jobState.Retries < jobState.MaxRetries
			if tt.maxRetries > 0 && canRetry != tt.shouldRetry {
				t.Errorf("Expected shouldRetry=%v, got %v (retries=%d, maxRetries=%d)",
					tt.shouldRetry, canRetry, tt.retries, tt.maxRetries)
			}
		})
	}
}

// TestJobStateTimeFields tests time-related fields
func TestJobStateTimeFields(t *testing.T) {
	now := time.Now()
	createdAt := now
	updatedAt := now.Add(1 * time.Hour)
	eta := now.Add(2 * time.Hour)

	jobState := &JobState{
		JobId:     "time-test",
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
		Eta:       eta,
	}

	if !jobState.CreatedAt.Equal(createdAt) {
		t.Error("CreatedAt not set correctly")
	}
	if !jobState.UpdatedAt.Equal(updatedAt) {
		t.Error("UpdatedAt not set correctly")
	}
	if !jobState.Eta.Equal(eta) {
		t.Error("Eta not set correctly")
	}

	// Test time ordering
	if !jobState.UpdatedAt.After(jobState.CreatedAt) {
		t.Error("UpdatedAt should be after CreatedAt")
	}
	if !jobState.Eta.After(jobState.UpdatedAt) {
		t.Error("Eta should be after UpdatedAt")
	}
}

