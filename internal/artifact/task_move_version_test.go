package artifact_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/artifact"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestArtifactMoveRejectsStaleInventoryVersion(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	if _, err := f.Store.Exec(context.Background(), "UPDATE artifacts SET version=version+1 WHERE id=?", a.ID); err != nil {
		t.Fatal(err)
	}
	_, err := artifact.New(f.Store).Move(context.Background(), f.Tenant.ID, a.ID, "received", "conserved", 1, f.Store.Now())
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale move err=%v", err)
	}
	var state string
	if err := f.Store.QueryRow(context.Background(), "SELECT state FROM artifacts WHERE id=?", a.ID).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "received" {
		t.Fatalf("stale move changed state=%s", state)
	}
}
