package outbox_test

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/gzheritage/internal/outbox"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestOutboxMarkDeliveredRequiresCurrentOwner(t *testing.T) {
	f := testsupport.New(t)
	svc := outbox.New(f.Store)
	now := f.Store.Now()
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		return svc.Enqueue(ctx, tx, f.Tenant.ID, "notice", "{}", now)
	}); err != nil {
		t.Fatal(err)
	}
	m, err := svc.Claim(context.Background(), "owner-a", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Mark(context.Background(), m.ID, "owner-b", true, "", now); err != nil {
		t.Fatal(err)
	}
	var state, owner string
	if err := f.Store.QueryRow(context.Background(), "SELECT state,COALESCE(lease_owner,'') FROM outbox_messages WHERE id=?", m.ID).Scan(&state, &owner); err != nil {
		t.Fatal(err)
	}
	if state != "leased" || owner != "owner-a" {
		t.Fatalf("state=%s owner=%s", state, owner)
	}
}
