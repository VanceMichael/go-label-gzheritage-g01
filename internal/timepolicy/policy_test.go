package timepolicy_test

import (
	"github.com/VanceMichael/gzheritage/internal/timepolicy"
	"testing"
	"time"
)

func TestPolicyUsesExhibitionTimezone(t *testing.T) {
	moment := time.Date(2026, 8, 23, 16, 0, 0, 0, time.UTC)
	p, err := timepolicy.New("Asia/Shanghai", func() time.Time { return moment })
	if err != nil {
		t.Fatal(err)
	}
	boundary := time.Date(2026, 8, 24, 0, 0, 0, 0, p.Location)
	if !p.AtBoundary(boundary) {
		t.Fatal("local midnight not recognized")
	}
	if !p.Due(boundary.Add(-time.Minute)) {
		t.Fatal("past deadline not due")
	}
	if p.Due(boundary.Add(time.Minute)) {
		t.Fatal("future deadline due")
	}
}
func TestPolicyRejectsReversedWindow(t *testing.T) {
	p, _ := timepolicy.New("Asia/Shanghai", nil)
	start := time.Now()
	if err := p.Window(start, start); err == nil {
		t.Fatal("equal window accepted")
	}
	if err := p.Window(start, start.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
}
