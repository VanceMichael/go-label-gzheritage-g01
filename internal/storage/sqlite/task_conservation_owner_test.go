package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/conservation"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestConservationCompletionRejectsStaleLeaseOwner(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	svc := conservation.New(f.Store)
	c, err := svc.Open(context.Background(), f.Tenant.ID, a.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := svc.Claim(context.Background(), f.Tenant.ID, c.ID, "owner-a", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	claimed.AssignedTo = "owner-b"
	claimed.LeaseToken = "wrong"
	err = f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		return f.Store.CompleteConservation(ctx, tx, claimed, f.Store.Now())
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale completion err=%v", err)
	}
}
