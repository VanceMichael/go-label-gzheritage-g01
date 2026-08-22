package venue_test

import (
	"github.com/VanceMichael/gzheritage/internal/venue"
	"testing"
	"time"
)

func TestEnvironmentAlertDeduplicationKeepsSeparateDisplayCases(t *testing.T) {
	now := time.Now()
	alerts := []venue.Alert{{VenueID: "hall", CaseID: "case-a", Kind: "humidity", Severity: "high", At: now}, {VenueID: "hall", CaseID: "case-b", Kind: "humidity", Severity: "high", At: now.Add(time.Second)}}
	got := venue.DeduplicateAlerts(alerts)
	if len(got) != 2 {
		t.Fatalf("alerts=%+v", got)
	}
}
