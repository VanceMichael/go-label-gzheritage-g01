package loan_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/loan"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestReceivingLoanRejectsAnItemAlreadyConsumedByAnotherFlow(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "available")
	l := f.Loan(t, []domain.Artifact{a})
	svc := loan.New(f.Store)
	if _, err := svc.Approve(context.Background(), f.Tenant.ID, l.ID, f.User.ID, "approve"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Dispatch(context.Background(), f.Tenant.ID, l.ID, f.User.ID, "dispatch"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Store.Exec(context.Background(), "UPDATE loan_items SET state='received' WHERE loan_id=?", l.ID); err != nil {
		t.Fatal(err)
	}
	_, err := svc.ReceiveBatch(context.Background(), f.Tenant.ID, l.ID, f.User.ID, "receive", map[string]string{a.ID: "pass"})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("receive err=%v", err)
	}
}
