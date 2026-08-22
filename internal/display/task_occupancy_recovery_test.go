package display_test

import (
	"github.com/VanceMichael/gzheritage/internal/display"
	"testing"
	"time"
)

func TestOccupancyRecoveryUsesMostRecentCaseOwner(t *testing.T) {
	old := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := old.Add(time.Hour)
	got := display.MergeOccupancies([]display.Occupancy{{CaseID: "case", ArtifactID: "old", ExhibitionID: "ex", Since: old}, {CaseID: "case", ArtifactID: "new", ExhibitionID: "ex", Since: newer}})
	if got["case"].ArtifactID != "new" {
		t.Fatalf("occupancy=%+v", got["case"])
	}
}
