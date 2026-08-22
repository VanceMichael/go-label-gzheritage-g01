package exhibition_test

import (
	"github.com/VanceMichael/gzheritage/internal/exhibition"
	"testing"
)

func TestExhibitionCannotOpenUntilEveryRequiredChecklistItemIsComplete(t *testing.T) {
	check := exhibition.Checklist{ExhibitionID: "exhibition", Items: []exhibition.ChecklistItem{{Code: "insurance", Label: "insurance", Required: true, Complete: false}, {Code: "security", Label: "security", Required: true, Complete: true}}}
	if check.Ready() {
		t.Fatal("incomplete checklist reported ready")
	}
}
