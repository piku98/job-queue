package state_store

import (
	"context"
	"fmt"
	"job-queue/types"
	"sync"
	"testing"
	"time"
)

// TestConcurrentCreateOperations tests race conditions when multiple goroutines create jobs
// RACE CONDITION: CreateJobState appends to s.jobStates (line 65) without holding s.lock
func TestConcurrentCreateOperations(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	numGoroutines := 50
	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	// Multiple goroutines creating jobs simultaneously
	for i := 0; i < numGoroutines; i++ {
		go func(index int) {
			defer wg.Done()
			err := store.CreateJobState(
				ctx,
				fmt.Sprintf("concurrent-job-%d", index),
				map[string]interface{}{"index": index},
				eta,
				3,
			)
			if err != nil {
				t.Errorf("Failed to create job %d: %v", index, err)
			}
		}(i)
	}

	wg.Wait()

	// Verify all jobs were created (may fail due to race conditions)
	jobs, err := store.GetJobStatesByStatus(ctx, types.Pending)
	if err != nil {
		t.Fatalf("Failed to get jobs: %v", err)
	}

	if len(jobs) != numGoroutines {
		t.Errorf("RACE CONDITION DETECTED: Expected %d jobs, got %d. Some creates may have been lost!", numGoroutines, len(jobs))
	}
}

// TestConcurrentReadWhileCreate tests race when reading while creating
// RACE CONDITION: GetJobStatesByStatus reads s.jobStates without lock while CreateJobState modifies it
func TestConcurrentReadWhileCreate(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	stopChan := make(chan bool)
	var wg sync.WaitGroup

	// Goroutine continuously reading
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stopChan:
				return
			default:
				// This can panic or return inconsistent data during concurrent modifications
				_, _ = store.GetJobStatesByStatus(ctx, types.Pending)
			}
		}
	}()

	// Goroutine continuously creating
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			_ = store.CreateJobState(ctx, "test-job", map[string]interface{}{}, eta, 3)
			time.Sleep(1 * time.Millisecond)
		}
	}()

	// Let them run for a bit
	time.Sleep(100 * time.Millisecond)
	close(stopChan)
	wg.Wait()

	t.Log("Test completed - if no panic occurred, the race may not have been triggered (run with -race flag)")
}

// TestConcurrentUpdateOperations tests race conditions when multiple goroutines update the same job
// RACE CONDITION: Multiple updates to the same job might interleave incorrectly
func TestConcurrentUpdateOperations(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	// Create a single job
	err := store.CreateJobState(ctx, "update-test-job", map[string]interface{}{}, eta, 3)
	if err != nil {
		t.Fatalf("Failed to create job: %v", err)
	}

	// Get the job ID
	jobs, _ := store.GetJobStatesByStatus(ctx, types.Pending)
	if len(jobs) == 0 {
		t.Fatal("No job created")
	}
	jobId := jobs[0].JobId

	numGoroutines := 20
	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	// Multiple goroutines updating the same job simultaneously
	for i := 0; i < numGoroutines; i++ {
		go func(index int) {
			defer wg.Done()
			updatedJob := types.JobState{
				JobId:      jobId,
				JobName:    "update-test-job",
				JobStatus:  types.JobStatus(index % 4), // Cycle through statuses
				Retries:    index,
				MaxRetries: 3,
				UpdatedAt:  time.Now(),
			}
			_ = store.UpdateJobState(ctx, updatedJob)
		}(i)
	}

	wg.Wait()

	// The final state is unpredictable due to race conditions
	finalJob, _ := store.GetJobStateById(ctx, jobId)
	t.Logf("Final job retries: %d (unpredictable due to concurrent updates)", finalJob.Retries)
}

// TestConcurrentDeleteOperations tests race conditions when deleting jobs
// RACE CONDITION: DeleteJobState modifies s.jobStates with lock, but other reads don't use lock
func TestConcurrentDeleteOperations(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	// Create multiple jobs
	numJobs := 10
	for i := 0; i < numJobs; i++ {
		_ = store.CreateJobState(ctx, "delete-test-job", map[string]interface{}{}, eta, 3)
	}

	jobs, _ := store.GetJobStatesByStatus(ctx, types.Pending)
	if len(jobs) != numJobs {
		t.Fatalf("Expected %d jobs, got %d", numJobs, len(jobs))
	}

	var wg sync.WaitGroup
	wg.Add(numJobs)

	// Delete all jobs concurrently
	for _, job := range jobs {
		go func(jobId string) {
			defer wg.Done()
			_ = store.DeleteJobState(ctx, jobId)
		}(job.JobId)
	}

	wg.Wait()

	// Verify all jobs were deleted
	remainingJobs, _ := store.GetJobStatesByStatus(ctx, types.Pending)
	if len(remainingJobs) != 0 {
		t.Errorf("RACE CONDITION DETECTED: Expected 0 jobs after deletion, got %d", len(remainingJobs))
	}
}

// TestConcurrentMixedOperations tests the worst case: create, read, update, delete all at once
// MULTIPLE RACE CONDITIONS: All operations happening simultaneously
func TestConcurrentMixedOperations(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	// Pre-create some jobs
	initialJobs := 20
	for i := 0; i < initialJobs; i++ {
		_ = store.CreateJobState(ctx, "mixed-test-job", map[string]interface{}{"index": i}, eta, 3)
	}

	var wg sync.WaitGroup
	stopChan := make(chan bool)

	// Goroutines creating jobs
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 50; i++ {
			select {
			case <-stopChan:
				return
			default:
				_ = store.CreateJobState(ctx, "new-job", map[string]interface{}{}, eta, 3)
				time.Sleep(2 * time.Millisecond)
			}
		}
	}()

	// Goroutines reading jobs
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stopChan:
					return
				default:
					_, _ = store.GetJobStatesByStatus(ctx, types.Pending)
					time.Sleep(1 * time.Millisecond)
				}
			}
		}()
	}

	// Goroutines updating jobs
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stopChan:
				return
			default:
				jobs, err := store.GetJobStatesByStatus(ctx, types.Pending)
				if err == nil && len(jobs) > 0 {
					// Update first job found
					job := jobs[0]
					job.JobStatus = types.Executing
					job.Retries++
					_ = store.UpdateJobState(ctx, *job)
				}
				time.Sleep(3 * time.Millisecond)
			}
		}
	}()

	// Goroutines deleting jobs
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stopChan:
				return
			default:
				jobs, err := store.GetJobStatesByStatus(ctx, types.Pending)
				if err == nil && len(jobs) > 10 {
					// Delete a job if we have more than 10
					_ = store.DeleteJobState(ctx, jobs[0].JobId)
				}
				time.Sleep(5 * time.Millisecond)
			}
		}
	}()

	// Let them run for a bit
	time.Sleep(200 * time.Millisecond)
	close(stopChan)
	wg.Wait()

	t.Log("Mixed operations test completed - run with -race flag to detect data races")
}

// TestConcurrentGetByIdWhileDelete tests reading a job while it's being deleted
// RACE CONDITION: GetJobStateById reads during DeleteJobState modification
func TestConcurrentGetByIdWhileDelete(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	// Create jobs
	for i := 0; i < 20; i++ {
		_ = store.CreateJobState(ctx, "getbyid-test", map[string]interface{}{}, eta, 3)
	}

	jobs, _ := store.GetJobStatesByStatus(ctx, types.Pending)
	if len(jobs) == 0 {
		t.Fatal("No jobs created")
	}

	var wg sync.WaitGroup
	stopChan := make(chan bool)

	// Goroutine continuously trying to get jobs by ID
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stopChan:
				return
			default:
				for _, job := range jobs {
					_, _ = store.GetJobStateById(ctx, job.JobId)
				}
			}
		}
	}()

	// Goroutine deleting jobs
	wg.Add(1)
	go func() {
		defer wg.Done()
		for _, job := range jobs {
			_ = store.DeleteJobState(ctx, job.JobId)
			time.Sleep(2 * time.Millisecond)
		}
	}()

	time.Sleep(100 * time.Millisecond)
	close(stopChan)
	wg.Wait()

	t.Log("GetById while delete test completed")
}

// TestSliceGrowthRaceCondition tests the specific race of slice growth during append
// RACE CONDITION: When slice grows (capacity exceeded), underlying array changes mid-read
func TestSliceGrowthRaceCondition(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	var wg sync.WaitGroup
	stopChan := make(chan bool)

	// Goroutine rapidly creating jobs (causing slice growth)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			select {
			case <-stopChan:
				return
			default:
				_ = store.CreateJobState(ctx, "growth-test", map[string]interface{}{}, eta, 3)
			}
		}
	}()

	// Multiple goroutines reading while slice is growing
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stopChan:
					return
				default:
					// This can crash or return inconsistent data during slice reallocation
					_, _ = store.GetJobStatesByStatus(ctx, types.Pending)
				}
			}
		}()
	}

	time.Sleep(100 * time.Millisecond)
	close(stopChan)
	wg.Wait()

	t.Log("Slice growth race test completed - run with -race to detect issues")
}

// TestDoubleDeleteRaceCondition tests deleting the same job twice concurrently
func TestDoubleDeleteRaceCondition(t *testing.T) {
	store := NewInMemoryStateStore()
	ctx := context.Background()
	now := time.Now()
	eta := now.Add(5 * time.Minute)

	// Create a job
	_ = store.CreateJobState(ctx, "double-delete-test", map[string]interface{}{}, eta, 3)

	jobs, _ := store.GetJobStatesByStatus(ctx, types.Pending)
	if len(jobs) == 0 {
		t.Fatal("No job created")
	}
	jobId := jobs[0].JobId

	var wg sync.WaitGroup
	numDeleteAttempts := 5

	// Multiple goroutines trying to delete the same job
	errors := make([]error, numDeleteAttempts)
	for i := 0; i < numDeleteAttempts; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			errors[index] = store.DeleteJobState(ctx, jobId)
		}(i)
	}

	wg.Wait()

	// Only one should succeed, rest should fail
	successCount := 0
	for _, err := range errors {
		if err == nil {
			successCount++
		}
	}

	t.Logf("Delete attempts: %d succeeded, %d failed", successCount, numDeleteAttempts-successCount)
	if successCount > 1 {
		t.Errorf("RACE CONDITION: Multiple deletes succeeded! Expected 1, got %d", successCount)
	}
}

