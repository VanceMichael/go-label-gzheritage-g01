package worker_test

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/gzheritage/internal/outbox"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"github.com/VanceMichael/gzheritage/internal/worker"
	"testing"
	"time"
)

func TestRecoveryRequeuesExpiredLeasedNotification(t *testing.T) {
	f := testsupport.New(t)
	svc := outbox.New(f.Store)
	now := f.Store.Now()
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		return svc.Enqueue(ctx, tx, f.Tenant.ID, "notice", "{}", now)
	}); err != nil {
		t.Fatal(err)
	}
	message, err := svc.Claim(context.Background(), "worker", now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Store.Exec(context.Background(), "UPDATE outbox_messages SET lease_until=? WHERE id=?", now.Add(-time.Minute), message.ID); err != nil {
		t.Fatal(err)
	}
	count, err := worker.NewRecovery(f.Store).RequeueExpiredOutbox(context.Background(), now)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("requeued=%d", count)
	}
}
