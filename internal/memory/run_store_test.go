package memory

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/autoforge/autoforge/pkg/types"
)

func TestRunStoreLatestRunIDUsesUpdatedAtBeforeLexicographicID(t *testing.T) {
	store := NewRunStore(t.TempDir())
	oldTime := time.Date(2026, 5, 13, 10, 0, 0, 0, time.UTC)
	newTime := oldTime.Add(time.Hour)

	if err := atomicJSONWrite(filepath.Join(store.RunDir("run-z-old"), "run.json"), &types.RunProjection{
		RunID:     "run-z-old",
		Status:    "running",
		StartedAt: oldTime,
		UpdatedAt: oldTime,
		Attempts:  map[string]types.AttemptProjection{},
	}); err != nil {
		t.Fatalf("write old run: %v", err)
	}
	if err := atomicJSONWrite(filepath.Join(store.RunDir("run-a-new"), "run.json"), &types.RunProjection{
		RunID:     "run-a-new",
		Status:    "running",
		StartedAt: newTime,
		UpdatedAt: newTime,
		Attempts:  map[string]types.AttemptProjection{},
	}); err != nil {
		t.Fatalf("write new run: %v", err)
	}

	got, err := store.LatestRunID()
	if err != nil {
		t.Fatalf("LatestRunID: %v", err)
	}
	if got != "run-a-new" {
		t.Fatalf("LatestRunID = %q, want most recently updated run-a-new", got)
	}
}

func TestRunStoreLatestRunIDUsesLexicographicTieBreaker(t *testing.T) {
	store := NewRunStore(t.TempDir())
	ts := time.Date(2026, 5, 13, 10, 0, 0, 0, time.UTC)

	for _, id := range []string{"run-a", "run-b"} {
		if err := atomicJSONWrite(filepath.Join(store.RunDir(id), "run.json"), &types.RunProjection{
			RunID:     id,
			Status:    "running",
			StartedAt: ts,
			UpdatedAt: ts,
			Attempts:  map[string]types.AttemptProjection{},
		}); err != nil {
			t.Fatalf("write run %s: %v", id, err)
		}
	}

	got, err := store.LatestRunID()
	if err != nil {
		t.Fatalf("LatestRunID: %v", err)
	}
	if got != "run-b" {
		t.Fatalf("LatestRunID = %q, want lexicographic tie-breaker run-b", got)
	}
}
