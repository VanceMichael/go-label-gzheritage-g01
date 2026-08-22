package loan_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/loan"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestReturnStillWaitsForResolvedIncidentClosure(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	l := f.Loan(t, []domain.Artifact{a})
	if _, err := f.Store.Exec(context.Background(), "UPDATE loan_requests SET state='received' WHERE id=?", l.ID); err != nil {
		t.Fatal(err)
	}
	i := domain.Incident{ID: "resolved-damage", TenantID: f.Tenant.ID, ArtifactID: a.ID, Kind: "damage", Severity: "high", State: domain.IncidentResolved, Description: "repaired", OpenedBy: f.User.ID, Version: 1, CreatedAt: f.Store.Now()}
	if err := f.Store.InsertIncident(context.Background(), i); err != nil {
		t.Fatal(err)
	}
	_, err := loan.New(f.Store).Return(context.Background(), f.Tenant.ID, l.ID, f.User.ID, "return")
	if !errors.Is(err, domain.ErrState) {
		t.Fatalf("return err=%v", err)
	}
}
