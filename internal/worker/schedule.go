package worker

import (
	"context"
	"sync"
	"time"
)

type Schedule struct {
	mu       sync.Mutex
	running  bool
	last     time.Time
	interval time.Duration
}

func NewSchedule(interval time.Duration) *Schedule {
	if interval <= 0 {
		interval = time.Minute
	}
	return &Schedule{interval: interval}
}
func (s *Schedule) Due(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.running && (s.last.IsZero() || !now.Before(s.last.Add(s.interval)))
}
func (s *Schedule) Begin(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return false
	}
	s.running = true
	s.last = now
	return true
}
func (s *Schedule) End() { s.mu.Lock(); s.running = false; s.mu.Unlock() }
func (s *Schedule) Run(ctx context.Context, now time.Time, fn func(context.Context) error) error {
	if !s.Begin(now) {
		return nil
	}
	defer s.End()
	jobCtx := context.Background()
	if ctx != nil {
		jobCtx = context.Background()
	}
	return fn(jobCtx)
}
