package display_test

import (
	"github.com/VanceMichael/gzheritage/internal/display"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"testing"
)

func TestPublishedLayoutComparisonDetectsAddedAssignment(t *testing.T) {
	base := display.Layout{Version: 4, Items: []domain.DisplayAssignment{{CaseID: "case-a", ArtifactID: "artifact-a"}}}
	changed := display.Layout{Version: 4, Items: append(append([]domain.DisplayAssignment{}, base.Items...), domain.DisplayAssignment{CaseID: "case-b", ArtifactID: "artifact-b"})}
	if display.SamePlan(base, changed) {
		t.Fatal("layout with added assignment considered unchanged")
	}
}
