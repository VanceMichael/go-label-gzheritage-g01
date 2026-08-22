package timepolicy_test

import (
	"github.com/VanceMichael/gzheritage/internal/timepolicy"
	"testing"
	"time"
)

func TestLoanIsDueAtOrAfterItsLocalDeadline(t *testing.T) {
	now := time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)
	p, err := timepolicy.New("Asia/Shanghai", func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	deadline := now.Add(-time.Minute)
	if !p.Due(deadline) {
		t.Fatal("past deadline not due")
	}
	if p.Due(now.Add(time.Minute)) {
		t.Fatal("future deadline marked due")
	}
}
