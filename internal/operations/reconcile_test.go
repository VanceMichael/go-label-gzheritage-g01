package operations_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/operations"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestReconcilerFindsActiveLoan(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "available")
	f.Loan(t, []domain.Artifact{a})
	findings, err := operations.New(f.Store).CheckExhibition(context.Background(), f.Tenant.ID, f.Exhibition.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].Kind != "active_loan" {
		t.Fatalf("findings=%+v", findings)
	}
}
func TestReconcilerStateValidationAndStaleBoundary(t *testing.T) {
	f := testsupport.New(t)
	r := operations.New(f.Store)
	a := f.Artifact(t, "available")
	if err := r.ValidateArtifactState(a); err != nil {
		t.Fatal(err)
	}
	a.State = "corrupt"
	if err := r.ValidateArtifactState(a); err == nil {
		t.Fatal("corrupt state accepted")
	}
	if !r.StaleBefore(f.Store.Now(), time.Hour).Before(f.Store.Now()) {
		t.Fatal("stale boundary")
	}
}
