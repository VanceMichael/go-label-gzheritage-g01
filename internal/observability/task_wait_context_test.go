package observability_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/observability"
	"testing"
	"time"
)

func TestWorkerWaitReturnsImmediatelyAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan error, 1)
	go func() { done <- observability.Wait(ctx, time.Hour) }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("cancelled wait returned success")
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("cancelled wait blocked")
	}
}
