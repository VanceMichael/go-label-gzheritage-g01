package conservation_test

import (
	"github.com/VanceMichael/gzheritage/internal/conservation"
	"testing"
	"time"
)

func TestConservationReportUsesLatestObservationForDecision(t *testing.T) {
	first := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	report := conservation.CaseReport{CaseID: "case", ArtifactID: "artifact", Observations: []conservation.Observation{{At: first, Kind: "condition", Value: "stable", Actor: "a"}, {At: first.Add(time.Hour), Kind: "condition", Value: "fragile", Actor: "b"}}}
	latest, ok := report.Latest("condition")
	if !ok || latest.Value != "fragile" {
		t.Fatalf("latest=%+v ok=%v", latest, ok)
	}
}
