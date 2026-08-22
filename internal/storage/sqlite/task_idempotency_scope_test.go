package sqlite_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"testing"
	"time"
)

func TestIdempotencyReadDoesNotReturnAnotherTenantResponse(t *testing.T) {
	s := open(t)
	now := s.Now()
	if _, err := s.SaveIdempotency(context.Background(), "tenant-a", "loan.create", "same-key", 201, map[string]string{"owner": "a"}, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveIdempotency(context.Background(), "tenant-b", "loan.create", "same-key", 201, map[string]string{"owner": "b"}, now); err != nil {
		t.Fatal(err)
	}
	got, err := s.ReadIdempotency(context.Background(), "tenant-b", "loan.create", "same-key")
	if err != nil {
		t.Fatal(err)
	}
	if string(got.Body) != "{\"owner\":\"b\"}" {
		t.Fatalf("response=%s", got.Body)
	}
	_ = time.Second
}
