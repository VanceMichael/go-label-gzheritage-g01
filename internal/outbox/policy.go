package outbox

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"time"
)

type RetryPolicy struct {
	MaxAttempts int
	Base        time.Duration
}

func (p RetryPolicy) Next(attempt int, now time.Time) (time.Time, error) {
	if p.MaxAttempts < 1 || p.Base <= 0 {
		return time.Time{}, domain.ErrInvalid
	}
	if attempt >= p.MaxAttempts {
		return time.Time{}, fmt.Errorf("%w: retry exhausted", domain.ErrUnavailable)
	}
	factor := time.Duration(1 << min(attempt, 8))
	return now.Add(p.Base * factor), nil
}
func (p RetryPolicy) Permanent(attempt int) bool { return attempt >= p.MaxAttempts-1 }
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
