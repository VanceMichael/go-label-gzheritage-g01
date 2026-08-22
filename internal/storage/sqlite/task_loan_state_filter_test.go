package sqlite_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestLoanListStateFilterReturnsOnlyRequestedLoans(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "available")
	b := f.Artifact(t, "available")
	requested := f.Loan(t, []domain.Artifact{a})
	returned := f.Loan(t, []domain.Artifact{b})
	if _, err := f.Store.Exec(context.Background(), "UPDATE loan_requests SET state='returned' WHERE id=?", returned.ID); err != nil {
		t.Fatal(err)
	}
	rows, total, err := f.Store.ListLoans(context.Background(), f.Tenant.ID, sqlite.LoanFilter{State: "requested", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(rows) != 1 || rows[0].ID != requested.ID {
		t.Fatalf("rows=%+v total=%d", rows, total)
	}
}
