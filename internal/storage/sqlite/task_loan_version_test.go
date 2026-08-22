package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestLoanTransitionRejectsStaleVersion(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "available")
	l := f.Loan(t, []domain.Artifact{a})
	err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		return f.Store.TransitionLoan(ctx, tx, f.Tenant.ID, l.ID, domain.LoanRequested, domain.LoanApproved, 99, f.Store.Now())
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale loan transition err=%v", err)
	}
}
