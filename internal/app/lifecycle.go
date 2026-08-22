package app

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Lifecycle struct {
	mu                   sync.Mutex
	started, stopped     bool
	startedAt, stoppedAt time.Time
}

func (l *Lifecycle) Start(at time.Time) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.started && !l.stopped {
		return fmt.Errorf("runtime already started")
	}
	l.started = true
	l.stopped = false
	l.startedAt = at
	return nil
}
func (l *Lifecycle) Stop(at time.Time) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.started {
		return fmt.Errorf("runtime was not started")
	}
	if l.stopped {
		return nil
	}
	l.stopped = true
	l.stoppedAt = at
	return nil
}
func (l *Lifecycle) Running() bool { l.mu.Lock(); defer l.mu.Unlock(); return l.started && !l.stopped }
func (l *Lifecycle) Wait(ctx context.Context) error {
	for {
		if !l.Running() {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Millisecond):
		}
	}
}
