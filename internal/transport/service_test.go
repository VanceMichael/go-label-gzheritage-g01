package transport_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"github.com/VanceMichael/gzheritage/internal/transport"
	"testing"
)

func TestTransportHandoffsMustFollowSealAndSequence(t *testing.T) {
	f := testsupport.New(t)
	svc := transport.New(f.Store)
	run, err := svc.Create(context.Background(), f.Tenant.ID, "", []string{"lender", "carrier", "museum"})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Start(context.Background(), f.Tenant.ID, run.ID); err != nil {
		t.Fatal(err)
	}
	_, handoffs, err := f.Store.FindTransport(context.Background(), f.Tenant.ID, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Confirm(context.Background(), f.Tenant.ID, run.ID, handoffs[0].ID, "wrong"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("wrong seal=%v", err)
	}
	got, err := svc.Confirm(context.Background(), f.Tenant.ID, run.ID, handoffs[0].ID, handoffs[0].SealCode)
	if err != nil {
		t.Fatal(err)
	}
	if got.CurrentSequence != 1 {
		t.Fatalf("sequence=%d", got.CurrentSequence)
	}
}
func TestTransportRequiresAtLeastTwoParties(t *testing.T) {
	f := testsupport.New(t)
	svc := transport.New(f.Store)
	if _, err := svc.Create(context.Background(), f.Tenant.ID, "loan", []string{"museum"}); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("one party=%v", err)
	}
}
func TestTransportPersistsAllHandoffsOnCreate(t *testing.T) {
	f := testsupport.New(t)
	svc := transport.New(f.Store)
	run, err := svc.Create(context.Background(), f.Tenant.ID, "", []string{"a", "b", "c", "d"})
	if err != nil {
		t.Fatal(err)
	}
	_, hs, err := f.Store.FindTransport(context.Background(), f.Tenant.ID, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(hs) != 3 {
		t.Fatalf("handoffs=%d", len(hs))
	}
	for n, h := range hs {
		if h.SequenceNo != n+1 || h.State != "pending" {
			t.Fatalf("handoff=%+v", h)
		}
	}
}
