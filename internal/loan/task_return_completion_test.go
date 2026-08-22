package loan_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/loan"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestCompletingReturnReleasesEveryReturnedArtifact(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "returning")
	l := f.Loan(t, []domain.Artifact{a})
	if _, err := f.Store.Exec(context.Background(), "UPDATE loan_requests SET state='returning' WHERE id=?", l.ID); err != nil {
		t.Fatal(err)
	}
	got, err := loan.New(f.Store).CompleteReturn(context.Background(), f.Tenant.ID, l.ID, f.User.ID, "return-complete")
	if err != nil || got.State != domain.LoanReturned {
		t.Fatalf("loan=%+v err=%v", got, err)
	}
	var state string
	if err := f.Store.QueryRow(context.Background(), "SELECT state FROM artifacts WHERE id=?", a.ID).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "available" {
		t.Fatalf("returned artifact remains %s", state)
	}
}
