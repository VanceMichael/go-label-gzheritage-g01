package worker_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"github.com/VanceMichael/gzheritage/internal/worker"
	"testing"
	"time"
)

func TestOverdueScanIncludesApprovedLoanPastDeadline(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "available")
	l := f.Loan(t, []domain.Artifact{a})
	if _, err := f.Store.Exec(context.Background(), "UPDATE loan_requests SET due_at=?,state='approved' WHERE id=?", f.Store.Now().Add(-time.Hour), l.ID); err != nil {
		t.Fatal(err)
	}
	items, err := worker.NewOverdueScanner(f.Store, time.UTC).ScanCandidates(context.Background(), f.Tenant.ID, f.Store.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].LoanID != l.ID {
		t.Fatalf("items=%+v", items)
	}
}
