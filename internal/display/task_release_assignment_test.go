package display_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/display"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestReleasingDisplayAssignmentFreesCaseAndArtifact(t *testing.T) {
	f := testsupport.New(t)
	if _, err := f.Store.Exec(context.Background(), "UPDATE exhibitions SET state='installing' WHERE id=?", f.Exhibition.ID); err != nil {
		t.Fatal(err)
	}
	a := f.Artifact(t, "received")
	assignment, err := display.New(f.Store).Assign(context.Background(), f.Tenant.ID, f.Exhibition.ID, f.Case.ID, a.ID, f.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := display.New(f.Store).Release(context.Background(), f.Tenant.ID, assignment.ID); err != nil {
		t.Fatal(err)
	}
	var state string
	if err := f.Store.QueryRow(context.Background(), "SELECT state FROM display_cases WHERE id=?", f.Case.ID).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "available" {
		t.Fatalf("case remains %s", state)
	}
}
