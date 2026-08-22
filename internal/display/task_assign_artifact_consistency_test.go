package display_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/display"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestDisplayAssignmentFailsWhenArtifactCannotEnterDisplay(t *testing.T) {
	f := testsupport.New(t)
	if _, err := f.Store.Exec(context.Background(), "UPDATE exhibitions SET state='installing' WHERE id=?", f.Exhibition.ID); err != nil {
		t.Fatal(err)
	}
	a := f.Artifact(t, "available")
	_, err := display.New(f.Store).Assign(context.Background(), f.Tenant.ID, f.Exhibition.ID, f.Case.ID, a.ID, f.User.ID)
	if err == nil {
		t.Fatal("assignment succeeded without artifact transition")
	}
	var assignments int
	if err := f.Store.QueryRow(context.Background(), "SELECT COUNT(*) FROM display_assignments WHERE artifact_id=?", a.ID).Scan(&assignments); err != nil {
		t.Fatal(err)
	}
	if assignments != 0 {
		t.Fatalf("assignment persisted=%d", assignments)
	}
}
