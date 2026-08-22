package worker_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/worker"
	"log/slog"
	"testing"
)

func TestNotificationSenderStopsOnCancelledWorkerContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := worker.NewLogSender(slog.Default()).Send(ctx, "loan.notice", "{}")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled send err=%v", err)
	}
}
