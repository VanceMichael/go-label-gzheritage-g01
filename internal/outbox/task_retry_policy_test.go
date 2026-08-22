package outbox_test

import (
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/outbox"
	"testing"
	"time"
)

func TestRetryPolicyKeepsTheLastAllowedAttemptRetryable(t *testing.T) {
	policy := outbox.RetryPolicy{MaxAttempts: 3, Base: time.Second}
	if policy.Permanent(0) {
		t.Fatal("first attempt marked permanent")
	}
	if policy.Permanent(2) {
		t.Fatal("last allowed retry was exhausted early")
	}
	if !policy.Permanent(3) {
		t.Fatal("attempt after limit remained retryable")
	}
	if _, err := policy.Next(3, time.Now()); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("exhaustion error=%v", err)
	}
}
