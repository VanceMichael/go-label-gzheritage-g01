package observability_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/observability"
	"testing"
	"time"
)

func TestCounterSnapshotIsIndependent(t *testing.T) {
	c := observability.NewCounter()
	c.Add("loans", 2)
	s := c.Snapshot()
	s["loans"] = 99
	if c.Get("loans") != 2 {
		t.Fatal("snapshot mutated counter")
	}
	timer := observability.StartTimer(c, "latency")
	timer.Stop()
	if c.Get("latency") < 0 {
		t.Fatal("negative timer")
	}
}
func TestWaitHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := observability.Wait(ctx, time.Hour); err == nil {
		t.Fatal("cancelled wait succeeded")
	}
	if err := observability.Wait(context.Background(), time.Millisecond); err != nil {
		t.Fatal(err)
	}
}
