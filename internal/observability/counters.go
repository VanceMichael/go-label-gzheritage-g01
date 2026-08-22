package observability

import (
	"context"
	"sync"
	"time"
)

type Counter struct {
	mu     sync.RWMutex
	values map[string]int64
}

func NewCounter() *Counter { return &Counter{values: map[string]int64{}} }
func (c *Counter) Add(name string, delta int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.values[name] += delta
}
func (c *Counter) Get(name string) int64 { c.mu.RLock(); defer c.mu.RUnlock(); return c.values[name] }
func (c *Counter) Snapshot() map[string]int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[string]int64, len(c.values))
	for k, v := range c.values {
		out[k] = v
	}
	return out
}

type Timer struct {
	Started time.Time
	Metric  *Counter
	Name    string
}

func StartTimer(c *Counter, name string) Timer {
	return Timer{Started: time.Now(), Metric: c, Name: name}
}
func (t Timer) Stop() {
	if t.Metric != nil {
		t.Metric.Add(t.Name, time.Since(t.Started).Microseconds())
	}
}
func Wait(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
