package worker_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"github.com/VanceMichael/gzheritage/internal/worker"
	"testing"
)

func TestClosingRecoveryRechecksActiveLoanBeforeResuming(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "available")
	_ = f.Loan(t, []domain.Artifact{a})
	if _, err := f.Store.Exec(context.Background(), "UPDATE exhibitions SET state='closing' WHERE id=?", f.Exhibition.ID); err != nil {
		t.Fatal(err)
	}
	if err := worker.NewRecovery(f.Store).ResumeClosing(context.Background(), f.Tenant.ID, f.Exhibition.ID); !errors.Is(err, domain.ErrState) {
		t.Fatalf("recovery err=%v", err)
	}
}
