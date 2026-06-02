package jobs

import (
	"errors"
	"time"

	"github.com/darius/fact-checker/internal/runs"
)

var (
	ErrInvalidJobStatusChange = errors.New("invalid job status transition")
	ErrInvalidRetryAttempt    = errors.New("retry requires a positive attempt count")
)

// ID identifies one asynchronous job.
type ID string

// Status describes execution state in the worker queue.
//
// This is intentionally separate from runs.Status because job execution and
// user-visible fact-check lifecycle are related but not the same concept.
type Status string

const (
	StatusQueued     Status = "queued"
	StatusProcessing Status = "processing"
	StatusCompleted  Status = "completed"
	StatusFailed     Status = "failed"
)

// Job is the worker-owned execution record for processing one run.
type Job struct {
	id           ID
	runID        runs.ID
	status       Status
	attemptCount int
	availableAt  time.Time
	claimedAt    *time.Time
	workerID     string
	lastError    string
}

// New creates a queued job for one fact-check run.
func New(id ID, runID runs.ID, now time.Time) Job {
	return Job{
		id:          id,
		runID:       runID,
		status:      StatusQueued,
		availableAt: now.UTC(),
	}
}

func (j Job) ID() ID {
	return j.id
}

func (j Job) RunID() runs.ID {
	return j.runID
}

func (j Job) Status() Status {
	return j.status
}

func (j Job) AttemptCount() int {
	return j.attemptCount
}

func (j Job) AvailableAt() time.Time {
	return j.availableAt
}

func (j Job) ClaimedAt() *time.Time {
	return j.claimedAt
}

func (j Job) WorkerID() string {
	return j.workerID
}

func (j Job) LastError() string {
	return j.lastError
}

func (j Job) IsTerminal() bool {
	return j.status == StatusCompleted || j.status == StatusFailed
}

// Claim moves a queued job into processing for one worker attempt.
func (j *Job) Claim(workerID string, now time.Time) error {
	if j.status != StatusQueued {
		return ErrInvalidJobStatusChange
	}

	claimedAt := now.UTC()
	j.status = StatusProcessing
	j.claimedAt = &claimedAt
	j.workerID = workerID
	j.attemptCount++

	return nil
}

func (j *Job) MarkCompleted() error {
	if j.status != StatusProcessing {
		return ErrInvalidJobStatusChange
	}

	j.status = StatusCompleted
	return nil
}

func (j *Job) MarkFailed(lastError string) error {
	if j.status != StatusProcessing {
		return ErrInvalidJobStatusChange
	}

	j.status = StatusFailed
	j.lastError = lastError
	return nil
}

// ScheduleRetry returns a failed processing attempt back to the queue with a
// later availability time.
func (j *Job) ScheduleRetry(lastError string, availableAt time.Time) error {
	if j.status != StatusProcessing {
		return ErrInvalidJobStatusChange
	}
	if j.attemptCount <= 0 {
		return ErrInvalidRetryAttempt
	}

	j.status = StatusQueued
	j.availableAt = availableAt.UTC()
	j.lastError = lastError
	j.claimedAt = nil
	j.workerID = ""

	return nil
}
