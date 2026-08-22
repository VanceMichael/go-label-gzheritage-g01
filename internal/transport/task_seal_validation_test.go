package transport_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"github.com/VanceMichael/gzheritage/internal/transport"
	"testing"
)

func TestHandoffWithWrongSealCannotAdvanceTransport(t *testing.T) {
	f := testsupport.New(t)
	run, err := transport.New(f.Store).Create(context.Background(), f.Tenant.ID, "", []string{"lender", "museum"})
	if err != nil {
		t.Fatal(err)
	}
	if err := transport.New(f.Store).Start(context.Background(), f.Tenant.ID, run.ID); err != nil {
		t.Fatal(err)
	}
	_, hs, err := f.Store.FindTransport(context.Background(), f.Tenant.ID, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	got, err := transport.New(f.Store).Confirm(context.Background(), f.Tenant.ID, run.ID, hs[0].ID, "wrong")
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("wrong seal err=%v", err)
	}
	if got.CurrentSequence != 0 {
		t.Fatalf("sequence=%d", got.CurrentSequence)
	}
}
