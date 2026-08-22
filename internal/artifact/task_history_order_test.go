package artifact_test

import (
	"github.com/VanceMichael/gzheritage/internal/artifact"
	"testing"
	"time"
)

func TestArtifactHistoryAcceptsChronologicalVersionSequence(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	entries := []artifact.HistoryEntry{{State: "received", Location: "dock", Actor: "a", Reason: "arrival", At: start, Version: 1}, {State: "conserved", Location: "lab", Actor: "b", Reason: "review", At: start.Add(time.Hour), Version: 2}}
	if err := artifact.ValidateHistory(entries); err != nil {
		t.Fatalf("history err=%v", err)
	}
}
