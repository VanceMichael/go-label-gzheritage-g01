package outbox_test

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/gzheritage/internal/outbox"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestOutboxDeliveryCanOnlyBeCompletedByCurrentLeaseOwner(t *testing.T) {
	f := testsupport.New(t)
	svc := outbox.New(f.Store)
	now := f.Store.Now()
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		return svc.Enqueue(ctx, tx, f.Tenant.ID, "loan.notice", "{}", now)
	}); err != nil {
		t.Fatal(err)
	}
	message, err := svc.Claim(context.Background(), "worker-a", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Mark(context.Background(), message.ID, "worker-b", true, "", now); err != nil {
		t.Fatal(err)
	}
	var state, owner string
	if err := f.Store.QueryRow(context.Background(), "SELECT state,COALESCE(lease_owner,'') FROM outbox_messages WHERE id=?", message.ID).Scan(&state, &owner); err != nil {
		t.Fatal(err)
	}
	if state == "delivered" || owner != "worker-a" {
		t.Fatalf("state=%s owner=%s", state, owner)
	}
}
