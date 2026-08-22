package sqlite_test

import (
	"context"
	"testing"
)

func TestIdempotencyReadReturnsRequestingTenantRecord(t *testing.T) {
	s := open(t)
	if _, err := s.SaveIdempotency(context.Background(), "tenant-a", "loan.create", "same-key", 201, map[string]string{"owner": "a"}, s.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveIdempotency(context.Background(), "tenant-b", "loan.create", "same-key", 201, map[string]string{"owner": "b"}, s.Now()); err != nil {
		t.Fatal(err)
	}
	got, err := s.ReadIdempotency(context.Background(), "tenant-b", "loan.create", "same-key")
	if err != nil {
		t.Fatal(err)
	}
	if string(got.Body) != "{\"owner\":\"b\"}" {
		t.Fatalf("response=%s", got.Body)
	}
}
