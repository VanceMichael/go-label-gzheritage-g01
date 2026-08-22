package security_test

import (
	"github.com/VanceMichael/gzheritage/internal/security"
	"testing"
	"time"
)

func TestExpiredSessionTokenCannotAuthorizeRequests(t *testing.T) {
	now := time.Now()
	token, err := security.NewToken(time.Minute, now)
	if err != nil {
		t.Fatal(err)
	}
	if security.Valid(token, now.Add(2*time.Minute)) {
		t.Fatal("expired token authorized")
	}
}
