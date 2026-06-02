package runs

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrEmptyClaimText      = errors.New("claim text must not be empty")
	ErrInvalidStatusChange = errors.New("invalid run status transition")
)

// ID identifies one fact-check run.
type ID string

// Status describes the user-visible lifecycle of a fact-check run.
//
// This is a run concern rather than a job concern because it describes where
// the fact-check stands from the product's perspective.
type Status string

const (
	StatusQueued     Status = "queued"
	StatusValidating Status = "validating"
	StatusRetrieving Status = "retrieving"
	StatusAnalyzing  Status = "analyzing"
	StatusCompleted  Status = "completed"
	StatusFailed     Status = "failed"
)

// Run is the aggregate root for one fact-check attempt over one submitted
// claim.
type Run struct {
	id         ID
	claimText  string
	status     Status
	createdAt  time.Time
	completedAt *time.Time
}

// New creates a run in the queued state.
func New(id ID, claimText string, now time.Time) (Run, error) {
	normalizedClaim := strings.TrimSpace(claimText)
	if normalizedClaim == "" {
		return Run{}, ErrEmptyClaimText
	}

	return Run{
		id:        id,
		claimText: normalizedClaim,
		status:    StatusQueued,
		createdAt: now.UTC(),
	}, nil
}

func (r Run) ID() ID {
	return r.id
}

func (r Run) ClaimText() string {
	return r.claimText
}

func (r Run) Status() Status {
	return r.status
}

func (r Run) CreatedAt() time.Time {
	return r.createdAt
}

func (r Run) CompletedAt() *time.Time {
	return r.completedAt
}

func (r Run) IsTerminal() bool {
	return r.status == StatusCompleted || r.status == StatusFailed
}

// TransitionTo applies a lifecycle change while guarding against illegal moves.
func (r *Run) TransitionTo(next Status, now time.Time) error {
	if !isValidTransition(r.status, next) {
		return ErrInvalidStatusChange
	}

	r.status = next
	if next == StatusCompleted || next == StatusFailed {
		completedAt := now.UTC()
		r.completedAt = &completedAt
	}

	return nil
}

func isValidTransition(current, next Status) bool {
	switch current {
	case StatusQueued:
		return next == StatusValidating || next == StatusFailed
	case StatusValidating:
		return next == StatusRetrieving || next == StatusFailed
	case StatusRetrieving:
		return next == StatusAnalyzing || next == StatusFailed
	case StatusAnalyzing:
		return next == StatusCompleted || next == StatusFailed
	case StatusCompleted, StatusFailed:
		return false
	default:
		return false
	}
}
