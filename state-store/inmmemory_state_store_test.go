package state_store

import (
	"context"
	"job-queue/types"
	"testing"
	"time"
)

// TestNewInMemoryStateStore tests creating a new InMemoryStateStore
func TestNewInMemoryStateStore(t *testing.T) {
	store := NewInMemoryStateStore()

	if store == nil {
		t.Fatal("Expected non-nil store")
	}
}

// TestCreateJobState tests creating job states
func TestCreateJobState(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	tests := []struct {
		name        string
		jobName     string
		jobMetadata map[string]interface{}
		eta         time.Time
		maxRetries  int
		expectError bool
	}{
		{
			name:        "Basic job creation",
			jobName:     "test-job",
			jobMetadata: map[string]interface{}{"key": "value"},
			eta:         eta,
			maxRetries:  3,
			expectError: false,
		},
		{
			name:        "Job with nil metadata",
			jobName:     "job-nil-metadata",
			jobMetadata: nil,
			eta:         eta,
			maxRetries:  5,
			expectError: false,
		},
		{
			name: "Job with complex metadata",
			jobName: "complex-job",
			jobMetadata: map[string]interface{}{
				"user":     "test-user",
				"priority": 10,
				"tags":     []string{"urgent", "batch"},
			},
			eta:         eta,
			maxRetries:  2,
			expectError: false,
		},
		{
			name:        "Job with zero max retries",
			jobName:     "no-retry-job",
			jobMetadata: map[string]interface{}{"retry": false},
			eta:         eta,
			maxRetries:  0,
			expectError: false,
		},
		{
			name:        "Job with future ETA",
			jobName:     "future-job",
			jobMetadata: map[string]interface{}{},
			eta:         now.Add(24 * time.Hour),
			maxRetries:  3,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := store.CreateJobState(ctx, tt.jobName, tt.jobMetadata, tt.eta, tt.maxRetries)

			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

// TestGetJobStateById tests retrieving job states by ID
func TestGetJobStateById(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	// Create a job first
	err := store.CreateJobState(ctx, "test-job", map[string]interface{}{"key": "value"}, eta, 3)
	if err != nil {
		t.Fatalf("Failed to create job state: %v", err)
	}

	tests := []struct {
		name        string
		jobId       string
		expectError bool
	}{
		{
			name:        "Get non-existent job",
			jobId:       "non-existent-id",
			expectError: true,
		},
		{
			name:        "Get with empty ID",
			jobId:       "",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jobState, err := store.GetJobStateById(ctx, tt.jobId)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
				if jobState != nil {
					t.Error("Expected nil jobState on error")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if jobState == nil {
					t.Error("Expected non-nil jobState")
				}
			}
		})
	}
}

// TestGetJobStateByIdSuccess tests successfully retrieving a job state
func TestGetJobStateByIdSuccess(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)
	jobName := "retrieve-test-job"
	metadata := map[string]interface{}{"test": "metadata"}

	// Create a job
	err := store.CreateJobState(ctx, jobName, metadata, eta, 3)
	if err != nil {
		t.Fatalf("Failed to create job state: %v", err)
	}

	// Get all jobs with Pending status to find our job ID
	jobs, err := store.GetJobStatesByStatus(ctx, types.Pending)
	if err != nil {
		t.Fatalf("Failed to get jobs by status: %v", err)
	}

	if len(jobs) == 0 {
		t.Fatal("No jobs found after creation")
	}

	// Get the first job's ID
	jobId := jobs[0].JobId

	// Now retrieve it by ID
	retrievedJob, err := store.GetJobStateById(ctx, jobId)
	if err != nil {
		t.Fatalf("Failed to retrieve job by ID: %v", err)
	}

	if retrievedJob == nil {
		t.Fatal("Retrieved job is nil")
	}

	if retrievedJob.JobId != jobId {
		t.Errorf("Expected JobId %s, got %s", jobId, retrievedJob.JobId)
	}
	if retrievedJob.JobName != jobName {
		t.Errorf("Expected JobName %s, got %s", jobName, retrievedJob.JobName)
	}
}

// TestUpdateJobState tests updating job states
func TestUpdateJobState(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	// Create a job first
	err := store.CreateJobState(ctx, "update-test-job", map[string]interface{}{"initial": "value"}, eta, 3)
	if err != nil {
		t.Fatalf("Failed to create job state: %v", err)
	}

	// Get the job to update it
	jobs, err := store.GetJobStatesByStatus(ctx, types.Pending)
	if err != nil || len(jobs) == 0 {
		t.Fatalf("Failed to get created job: %v", err)
	}

	originalJob := jobs[0]

	tests := []struct {
		name        string
		jobState    types.JobState
		expectError bool
	}{
		{
			name: "Update existing job status",
			jobState: types.JobState{
				JobId:       originalJob.JobId,
				JobName:     originalJob.JobName,
				JobStatus:   types.Executing,
				JobMetadata: originalJob.JobMetadata,
				Eta:         originalJob.Eta,
				CreatedAt:   originalJob.CreatedAt,
				UpdatedAt:   time.Now(),
				Retries:     0,
				MaxRetries:  originalJob.MaxRetries,
			},
			expectError: false,
		},
		{
			name: "Update non-existent job",
			jobState: types.JobState{
				JobId:     "non-existent-id",
				JobName:   "non-existent",
				JobStatus: types.Pending,
			},
			expectError: true,
		},
		{
			name: "Update job metadata",
			jobState: types.JobState{
				JobId:       originalJob.JobId,
				JobName:     originalJob.JobName,
				JobStatus:   types.Success,
				JobMetadata: map[string]interface{}{"updated": "metadata"},
				Eta:         originalJob.Eta,
				CreatedAt:   originalJob.CreatedAt,
				UpdatedAt:   time.Now(),
				Retries:     1,
				MaxRetries:  originalJob.MaxRetries,
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := store.UpdateJobState(ctx, tt.jobState)

			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

// TestDeleteJobState tests deleting job states
func TestDeleteJobState(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	tests := []struct {
		name        string
		setupJobs   int
		deleteId    string
		expectError bool
	}{
		{
			name:        "Delete non-existent job",
			setupJobs:   0,
			deleteId:    "non-existent-id",
			expectError: true,
		},
		{
			name:        "Delete with empty ID",
			setupJobs:   1,
			deleteId:    "",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewInMemoryStateStore()

			// Setup jobs
			for i := 0; i < tt.setupJobs; i++ {
				err := store.CreateJobState(ctx, "delete-test-job", map[string]interface{}{}, eta, 3)
				if err != nil {
					t.Fatalf("Failed to create job state: %v", err)
				}
			}

			err := store.DeleteJobState(ctx, tt.deleteId)

			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

// TestDeleteJobStateSuccess tests successfully deleting a job
func TestDeleteJobStateSuccess(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	// Create a job
	err := store.CreateJobState(ctx, "delete-success-test", map[string]interface{}{}, eta, 3)
	if err != nil {
		t.Fatalf("Failed to create job state: %v", err)
	}

	// Get the job ID
	jobs, err := store.GetJobStatesByStatus(ctx, types.Pending)
	if err != nil || len(jobs) == 0 {
		t.Fatalf("Failed to get created job: %v", err)
	}

	jobId := jobs[0].JobId
	initialCount := len(jobs)

	// Delete the job
	err = store.DeleteJobState(ctx, jobId)
	if err != nil {
		t.Fatalf("Failed to delete job: %v", err)
	}

	// Verify deletion
	jobs, err = store.GetJobStatesByStatus(ctx, types.Pending)
	if err != nil {
		t.Fatalf("Failed to get jobs after deletion: %v", err)
	}

	if len(jobs) != initialCount-1 {
		t.Errorf("Expected %d jobs after deletion, got %d", initialCount-1, len(jobs))
	}

	// Try to get the deleted job
	deletedJob, err := store.GetJobStateById(ctx, jobId)
	if err == nil {
		t.Error("Expected error when getting deleted job")
	}
	if deletedJob != nil {
		t.Error("Expected nil job after deletion")
	}
}

// TestGetJobStatesByStatus tests retrieving jobs by status
func TestGetJobStatesByStatus(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	// Create jobs with different initial status (all Pending by default)
	for i := 0; i < 5; i++ {
		err := store.CreateJobState(ctx, "status-test-job", map[string]interface{}{}, eta, 3)
		if err != nil {
			t.Fatalf("Failed to create job state: %v", err)
		}
	}

	tests := []struct {
		name          string
		status        types.JobStatus
		expectedCount int
	}{
		{
			name:          "Get Pending jobs",
			status:        types.Pending,
			expectedCount: 5,
		},
		{
			name:          "Get Executing jobs",
			status:        types.Executing,
			expectedCount: 0,
		},
		{
			name:          "Get Success jobs",
			status:        types.Success,
			expectedCount: 0,
		},
		{
			name:          "Get Failure jobs",
			status:        types.Failure,
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jobs, err := store.GetJobStatesByStatus(ctx, tt.status)
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if len(jobs) != tt.expectedCount {
				t.Errorf("Expected %d jobs with status %v, got %d", tt.expectedCount, tt.status, len(jobs))
			}

			// Verify all returned jobs have the requested status
			for _, job := range jobs {
				if job.JobStatus != tt.status {
					t.Errorf("Expected job status %v, got %v", tt.status, job.JobStatus)
				}
			}
		})
	}
}

// TestGetJobStatesByStatusAfterUpdate tests retrieving jobs by status after updates
func TestGetJobStatesByStatusAfterUpdate(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	// Create jobs
	for i := 0; i < 3; i++ {
		err := store.CreateJobState(ctx, "update-status-test", map[string]interface{}{}, eta, 3)
		if err != nil {
			t.Fatalf("Failed to create job state: %v", err)
		}
	}

	// Get all pending jobs
	pendingJobs, err := store.GetJobStatesByStatus(ctx, types.Pending)
	if err != nil {
		t.Fatalf("Failed to get pending jobs: %v", err)
	}

	if len(pendingJobs) != 3 {
		t.Fatalf("Expected 3 pending jobs, got %d", len(pendingJobs))
	}

	// Update one job to Executing
	updatedJob := *pendingJobs[0]
	updatedJob.JobStatus = types.Executing
	err = store.UpdateJobState(ctx, updatedJob)
	if err != nil {
		t.Fatalf("Failed to update job state: %v", err)
	}

	// Update another job to Success
	successJob := *pendingJobs[1]
	successJob.JobStatus = types.Success
	err = store.UpdateJobState(ctx, successJob)
	if err != nil {
		t.Fatalf("Failed to update job state: %v", err)
	}

	// Verify counts by status
	pendingJobs, _ = store.GetJobStatesByStatus(ctx, types.Pending)
	executingJobs, _ := store.GetJobStatesByStatus(ctx, types.Executing)
	successJobs, _ := store.GetJobStatesByStatus(ctx, types.Success)

	if len(pendingJobs) != 1 {
		t.Errorf("Expected 1 pending job, got %d", len(pendingJobs))
	}
	if len(executingJobs) != 1 {
		t.Errorf("Expected 1 executing job, got %d", len(executingJobs))
	}
	if len(successJobs) != 1 {
		t.Errorf("Expected 1 success job, got %d", len(successJobs))
	}
}

// TestConcurrentJobCreation tests creating multiple jobs
func TestConcurrentJobCreation(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	// Create multiple jobs sequentially to avoid race conditions in the test
	numJobs := 10
	for i := 0; i < numJobs; i++ {
		err := store.CreateJobState(
			ctx,
			"multi-job",
			map[string]interface{}{"index": i},
			eta,
			3,
		)
		if err != nil {
			t.Errorf("Failed to create job %d: %v", i, err)
		}
	}

	// Verify all jobs were created
	jobs, err := store.GetJobStatesByStatus(ctx, types.Pending)
	if err != nil {
		t.Fatalf("Failed to get jobs: %v", err)
	}

	if len(jobs) != numJobs {
		t.Errorf("Expected %d jobs, got %d", numJobs, len(jobs))
	}

	// Verify each job has correct metadata
	indexMap := make(map[int]bool)
	for _, job := range jobs {
		if job.JobName != "multi-job" {
			t.Errorf("Expected job name 'multi-job', got '%s'", job.JobName)
		}
		if index, ok := job.JobMetadata["index"].(int); ok {
			if indexMap[index] {
				t.Errorf("Duplicate job index found: %d", index)
			}
			indexMap[index] = true
		}
	}
}

// TestJobStateLifecycle tests the full lifecycle of a job
func TestJobStateLifecycle(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	// 1. Create job
	jobName := "lifecycle-job"
	metadata := map[string]interface{}{"test": "lifecycle"}
	err := store.CreateJobState(ctx, jobName, metadata, eta, 3)
	if err != nil {
		t.Fatalf("Failed to create job: %v", err)
	}

	// 2. Get job
	jobs, err := store.GetJobStatesByStatus(ctx, types.Pending)
	if err != nil || len(jobs) == 0 {
		t.Fatalf("Failed to get created job: %v", err)
	}
	jobId := jobs[0].JobId

	// 3. Update job to Executing
	executingJob := *jobs[0]
	executingJob.JobStatus = types.Executing
	executingJob.UpdatedAt = time.Now()
	err = store.UpdateJobState(ctx, executingJob)
	if err != nil {
		t.Fatalf("Failed to update job to executing: %v", err)
	}

	// 4. Verify status change
	executingJobs, err := store.GetJobStatesByStatus(ctx, types.Executing)
	if err != nil || len(executingJobs) != 1 {
		t.Fatalf("Job not in executing state")
	}

	// 5. Update job to Success
	successJob := executingJob
	successJob.JobStatus = types.Success
	successJob.UpdatedAt = time.Now()
	err = store.UpdateJobState(ctx, successJob)
	if err != nil {
		t.Fatalf("Failed to update job to success: %v", err)
	}

	// 6. Verify final status
	successJobs, err := store.GetJobStatesByStatus(ctx, types.Success)
	if err != nil || len(successJobs) != 1 {
		t.Fatalf("Job not in success state")
	}

	// 7. Delete job
	err = store.DeleteJobState(ctx, jobId)
	if err != nil {
		t.Fatalf("Failed to delete job: %v", err)
	}

	// 8. Verify deletion
	_, err = store.GetJobStateById(ctx, jobId)
	if err == nil {
		t.Error("Job should not exist after deletion")
	}
}

// TestEmptyStore tests operations on an empty store
func TestEmptyStore(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()

	// Get jobs from empty store
	jobs, err := store.GetJobStatesByStatus(ctx, types.Pending)
	if err != nil {
		t.Errorf("Unexpected error on empty store: %v", err)
	}
	if len(jobs) != 0 {
		t.Errorf("Expected 0 jobs in empty store, got %d", len(jobs))
	}

	// Get job by ID from empty store
	_, err = store.GetJobStateById(ctx, "non-existent")
	if err == nil {
		t.Error("Expected error when getting job from empty store")
	}

	// Delete from empty store
	err = store.DeleteJobState(ctx, "non-existent")
	if err == nil {
		t.Error("Expected error when deleting from empty store")
	}
}

// TestJobMetadataTypes tests various types in job metadata
func TestJobMetadataTypes(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	tests := []struct {
		name     string
		metadata map[string]interface{}
	}{
		{
			name:     "String metadata",
			metadata: map[string]interface{}{"key": "value"},
		},
		{
			name:     "Int metadata",
			metadata: map[string]interface{}{"count": 42},
		},
		{
			name:     "Float metadata",
			metadata: map[string]interface{}{"price": 99.99},
		},
		{
			name:     "Bool metadata",
			metadata: map[string]interface{}{"active": true},
		},
		{
			name:     "Slice metadata",
			metadata: map[string]interface{}{"tags": []string{"tag1", "tag2"}},
		},
		{
			name: "Map metadata",
			metadata: map[string]interface{}{
				"nested": map[string]interface{}{
					"key": "value",
				},
			},
		},
		{
			name: "Mixed types metadata",
			metadata: map[string]interface{}{
				"string": "value",
				"int":    42,
				"float":  3.14,
				"bool":   true,
				"slice":  []int{1, 2, 3},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := store.CreateJobState(ctx, "metadata-types-test", tt.metadata, eta, 3)
			if err != nil {
				t.Errorf("Failed to create job with %s: %v", tt.name, err)
			}
		})
	}
}

// TestMultipleStores tests that multiple stores are independent
func TestMultipleStores(t *testing.T) {
	store1 := NewInMemoryStateStore()
	store2 := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	// Create job in store1
	err := store1.CreateJobState(ctx, "store1-job", map[string]interface{}{}, eta, 3)
	if err != nil {
		t.Fatalf("Failed to create job in store1: %v", err)
	}

	// Create different job in store2
	err = store2.CreateJobState(ctx, "store2-job", map[string]interface{}{}, eta, 3)
	if err != nil {
		t.Fatalf("Failed to create job in store2: %v", err)
	}

	// Verify store1 has only 1 job
	jobs1, _ := store1.GetJobStatesByStatus(ctx, types.Pending)
	if len(jobs1) != 1 {
		t.Errorf("Store1 should have 1 job, got %d", len(jobs1))
	}

	// Verify store2 has only 1 job
	jobs2, _ := store2.GetJobStatesByStatus(ctx, types.Pending)
	if len(jobs2) != 1 {
		t.Errorf("Store2 should have 1 job, got %d", len(jobs2))
	}

	// Verify they're different jobs
	if jobs1[0].JobId == jobs2[0].JobId {
		t.Error("Jobs in different stores should have different IDs")
	}
}

