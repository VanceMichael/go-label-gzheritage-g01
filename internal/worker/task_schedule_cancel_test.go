package worker_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/worker"
	"testing"
	"time"
)

func TestScheduledWorkStopsWhenRuntimeContextIsCancelled(t *testing.T) {
	schedule := worker.NewSchedule(time.Minute)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	err := schedule.Run(ctx, time.Now(), func(ctx context.Context) error { called = true; return ctx.Err() })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err=%v", err)
	}
	if called {
		t.Fatal("cancelled scheduled work ran")
	}
}
