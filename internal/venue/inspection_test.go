package venue_test

import (
	"github.com/VanceMichael/gzheritage/internal/venue"
	"testing"
	"time"
)

func TestInspectionConsolidationKeepsLatestResult(t *testing.T) {
	first := venue.Inspection{CaseID: "case", Inspector: "a", Result: "pass", Note: "stable", At: time.Unix(1, 0)}
	second := first
	second.Inspector = "b"
	second.At = time.Unix(2, 0)
	second.Result = "review"
	got := venue.Consolidate([]venue.Inspection{second, first})
	if got.Inspector != "b" || got.Result != "review" {
		t.Fatalf("got=%+v", got)
	}
}
