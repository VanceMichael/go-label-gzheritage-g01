package display_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/display"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestReleaseReturnsDisplayedArtifactToStorage(t *testing.T) {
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
	var state, location string
	f.Store.QueryRow(context.Background(), "SELECT state,current_location FROM artifacts WHERE id=?", a.ID).Scan(&state, &location)
	if state != "received" || location != "storage" {
		t.Fatalf("artifact=%s/%s", state, location)
	}
}
