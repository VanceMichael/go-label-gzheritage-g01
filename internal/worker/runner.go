package worker

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/outbox"
	"log/slog"
	"sync"
	"time"
)

type Sender interface {
	Send(context.Context, string, string) error
}
type Runner struct {
	outbox   *outbox.Service
	sender   Sender
	interval time.Duration
	logger   *slog.Logger
	wg       sync.WaitGroup
}

func New(out *outbox.Service, sender Sender, interval time.Duration, logger *slog.Logger) *Runner {
	if interval <= 0 {
		interval = time.Second
	}
	return &Runner{outbox: out, sender: sender, interval: interval, logger: logger}
}
func (r *Runner) Start(ctx context.Context) {
	r.wg.Add(2)
	go func() { defer r.wg.Done(); r.loop(ctx) }()
	go func() { defer r.wg.Done(); r.overdue(ctx) }()
}
func (r *Runner) Wait() { r.wg.Wait() }
func (r *Runner) loop(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			m, err := r.outbox.Claim(ctx, "outbox-worker", now)
			if err != nil {
				continue
			}
			err = r.sender.Send(ctx, m.Topic, m.PayloadJSON)
			if err != nil {
				_ = r.outbox.Mark(context.Background(), m.ID, "outbox-worker", false, err.Error(), now)
			} else {
				_ = r.outbox.Mark(ctx, m.ID, "outbox-worker", true, "", now)
			}
		}
	}
}
func (r *Runner) overdue(ctx context.Context) {
	ticker := time.NewTicker(r.interval * 3)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if r.logger != nil {
				r.logger.Debug("overdue scan", "at", time.Now().UTC())
			}
		}
	}
}
