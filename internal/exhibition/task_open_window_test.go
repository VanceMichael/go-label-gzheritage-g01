package exhibition_test

import (
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/exhibition"
	"testing"
	"time"
)

func TestExhibitionCannotOpenBeforeItsScheduledWindow(t *testing.T) {
	now := time.Date(2026, 8, 23, 10, 0, 0, 0, time.UTC)
	if err := exhibition.OpenWindow(now.Add(time.Hour), now.Add(2*time.Hour), now); err == nil {
		t.Fatal("future exhibition opened")
	}
	_ = domain.ErrState
}
