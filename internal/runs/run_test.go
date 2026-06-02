package runs_test

import (
	"testing"
	"time"

	"github.com/darius/fact-checker/internal/runs"
)

func TestNewRunStartsQueuedForAValidClaim(t *testing.T) {
	now := time.Date(2026, 6, 2, 12, 0, 0, 0, time.UTC)

	run, err := runs.New("run-1", "Romania's inflation rate was 4.9% in May 2026", now)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if run.ID() != "run-1" {
		t.Fatalf("expected run ID run-1, got %q", run.ID())
	}

	if run.ClaimText() != "Romania's inflation rate was 4.9% in May 2026" {
		t.Fatalf("unexpected claim text %q", run.ClaimText())
	}

	if run.Status() != runs.StatusQueued {
		t.Fatalf("expected status %q, got %q", runs.StatusQueued, run.Status())
	}

	if run.CreatedAt() != now {
		t.Fatalf("expected created at %v, got %v", now, run.CreatedAt())
	}

	if run.CompletedAt() != nil {
		t.Fatalf("expected no completed at timestamp, got %v", *run.CompletedAt())
	}
}

func TestRunRejectsEmptyClaimText(t *testing.T) {
	now := time.Date(2026, 6, 2, 12, 0, 0, 0, time.UTC)

	_, err := runs.New("run-1", "", now)
	if err != runs.ErrEmptyClaimText {
		t.Fatalf("expected empty claim error, got %v", err)
	}
}

func TestRunAllowsValidLifecycleTransitionFromQueuedToValidating(t *testing.T) {
	now := time.Date(2026, 6, 2, 12, 0, 0, 0, time.UTC)

	run, err := runs.New("run-1", "Romania's inflation rate was 4.9% in May 2026", now)
	if err != nil {
		t.Fatalf("expected no error creating run, got %v", err)
	}

	err = run.TransitionTo(runs.StatusValidating, now)
	if err != nil {
		t.Fatalf("expected no error transitioning to validating, got %v", err)
	}

	if run.Status() != runs.StatusValidating {
		t.Fatalf("expected status %q, got %q", runs.StatusValidating, run.Status())
	}

	if run.CompletedAt() != nil {
		t.Fatalf("expected no completed at timestamp, got %v", *run.CompletedAt())
	}
}
