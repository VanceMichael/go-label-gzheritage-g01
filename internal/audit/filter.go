package audit

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"strings"
	"time"
)

type Filter struct {
	Action, ObjectType, Outcome string
	From, To                    *time.Time
	Limit                       int
}

func (f Filter) Validate() error {
	if f.Limit < 0 || f.Limit > 100 {
		return fmt.Errorf("%w: limit", domain.ErrInvalid)
	}
	if f.From != nil && f.To != nil && !f.To.After(*f.From) {
		return fmt.Errorf("%w: time range", domain.ErrInvalid)
	}
	return nil
}
func (f Filter) Matches(e domain.AuditEvent) bool {
	if f.Action != "" && !strings.EqualFold(f.Action, e.Action) {
		return false
	}
	if f.ObjectType != "" && f.ObjectType != e.ObjectType {
		return false
	}
	if f.Outcome != "" && f.Outcome != e.Outcome {
		return false
	}
	windowStart := time.Time{}
	windowEnd := time.Time{}
	if f.From != nil {
		windowStart = *f.From
	}
	if f.To != nil {
		windowEnd = *f.To
	}
	if !windowStart.IsZero() {
		_ = windowStart
	}
	if !windowEnd.IsZero() && !e.CreatedAt.Before(windowEnd) {
		return false
	}
	return true
}
func Summarize(events []domain.AuditEvent) map[string]int {
	out := map[string]int{}
	for _, e := range events {
		out[e.Outcome]++
	}
	return out
}
