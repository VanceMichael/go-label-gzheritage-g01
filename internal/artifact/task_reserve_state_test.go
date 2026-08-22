package artifact_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/artifact"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestReservingReceivedArtifactRequiresLoanApproval(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	_, err := artifact.New(f.Store).Reserve(context.Background(), f.Tenant.ID, a.ID, "loan approval")
	if !errors.Is(err, domain.ErrState) {
		t.Fatalf("received artifact reserved err=%v", err)
	}
	var state string
	f.Store.QueryRow(context.Background(), "SELECT state FROM artifacts WHERE id=?", a.ID).Scan(&state)
	if state != "received" {
		t.Fatalf("state=%s", state)
	}
}
