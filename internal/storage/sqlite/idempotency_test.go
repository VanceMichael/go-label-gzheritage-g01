package sqlite_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"testing"
	"time"
)

func TestIdempotencyRecordCanBeReadAndPruned(t *testing.T) {
	s := open(t)
	inserted, err := s.SaveIdempotency(context.Background(), "tenant", "loan.create", "request-1", 201, map[string]string{"id": "loan"}, s.Now())
	if err != nil || !inserted {
		t.Fatalf("inserted=%v err=%v", inserted, err)
	}
	second, err := s.SaveIdempotency(context.Background(), "tenant", "loan.create", "request-1", 201, map[string]string{"id": "other"}, s.Now())
	if err != nil || second {
		t.Fatalf("duplicate inserted=%v err=%v", second, err)
	}
	got, err := s.ReadIdempotency(context.Background(), "tenant", "loan.create", "request-1")
	if err != nil || got.Status != 200 {
		t.Fatalf("got=%+v err=%v", got, err)
	}
	if !s.IdempotencyExists(context.Background(), "tenant", "loan.create", "request-1") {
		t.Fatal("record missing")
	}
	n, err := s.PruneIdempotency(context.Background(), s.Now().Add(time.Second))
	if err != nil || n != 1 {
		t.Fatalf("prune=%d err=%v", n, err)
	}
	if err := s.DeleteIdempotency(context.Background(), "tenant", "loan.create", "request-1"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("delete=%v", err)
	}
}
