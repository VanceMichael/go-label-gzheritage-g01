package incident_test

import (
	"github.com/VanceMichael/gzheritage/internal/incident"
	"testing"
	"time"
)

func TestIncidentTimelineIsIncompleteUntilClosureIsRecorded(t *testing.T) {
	now := time.Now()
	entries := []incident.TimelineEntry{{State: "open", At: now}, {State: "investigating", At: now.Add(time.Minute)}, {State: "resolved", At: now.Add(2 * time.Minute)}}
	if incident.TimelineComplete(entries) {
		t.Fatal("unclosed incident reported complete")
	}
}
