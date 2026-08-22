package worker_test

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/outbox"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"github.com/VanceMichael/gzheritage/internal/worker"
	"log/slog"
	"testing"
	"time"
)

type sender struct{ called chan struct{} }

func (s *sender) Send(ctx context.Context, topic, payload string) error {
	select {
	case s.called <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func TestRunnerStopsAndWaitsForWorkers(t *testing.T) {
	s, err := sqlite.Open(t.TempDir()+"/worker.db", domain.RealClock{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	tenant := domain.Tenant{ID: "worker-tenant", Name: "Worker", Timezone: "Asia/Shanghai", CreatedAt: s.Now()}
	if err := s.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return s.InsertTenant(ctx, tx, tenant) }); err != nil {
		t.Fatal(err)
	}
	out := outbox.New(s)
	now := s.Now()
	if err := s.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		return out.Enqueue(ctx, tx, tenant.ID, "audit", "{}", now)
	}); err != nil {
		t.Fatal(err)
	}
	sender := &sender{called: make(chan struct{}, 1)}
	runner := worker.New(out, sender, 10*time.Millisecond, slog.Default())
	ctx, cancel := context.WithCancel(context.Background())
	runner.Start(ctx)
	select {
	case <-sender.called:
	case <-time.After(time.Second):
		t.Fatal("worker did not deliver")
	}
	cancel()
	done := make(chan struct{})
	go func() { runner.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker did not stop")
	}
}
func TestLogSenderHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := worker.NewLogSender(slog.Default()).Send(ctx, "topic", "payload"); err == nil {
		t.Fatal("cancelled send succeeded")
	}
}
