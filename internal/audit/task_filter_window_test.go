package audit_test

import (
	"github.com/VanceMichael/gzheritage/internal/audit"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"testing"
	"time"
)

func TestAuditWindowExcludesEventsOutsideTheReviewPeriod(t *testing.T) {
	at := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	from := at.Add(-time.Hour)
	to := at.Add(time.Hour)
	f := audit.Filter{From: &from, To: &to}
	inside := domain.AuditEvent{CreatedAt: at}
	before := domain.AuditEvent{CreatedAt: from.Add(-time.Minute)}
	after := domain.AuditEvent{CreatedAt: to}
	if !f.Matches(inside) || f.Matches(before) || f.Matches(after) {
		t.Fatalf("window mismatch inside=%v before=%v after=%v", f.Matches(inside), f.Matches(before), f.Matches(after))
	}
}
