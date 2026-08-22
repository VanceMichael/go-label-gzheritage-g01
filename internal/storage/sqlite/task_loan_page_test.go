package sqlite_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestLoanPageCountUsesTheSameStateFilterAsRows(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "available")
	b := f.Artifact(t, "available")
	first := f.Loan(t, []domain.Artifact{a})
	second := f.Loan(t, []domain.Artifact{b})
	if _, err := f.Store.Exec(context.Background(), "UPDATE loan_requests SET state='returned' WHERE id=?", second.ID); err != nil {
		t.Fatal(err)
	}
	rows, total, err := f.Store.ListLoans(context.Background(), f.Tenant.ID, sqlite.LoanFilter{State: "requested", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || total != 1 {
		t.Fatalf("rows=%d total=%d", len(rows), total)
	}
	if rows[0].ID != first.ID {
		t.Fatalf("row=%+v", rows[0])
	}
}
