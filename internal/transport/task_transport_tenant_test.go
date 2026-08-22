package transport_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestTransportLookupNeverReturnsAnotherMuseumRun(t *testing.T) {
	f := testsupport.New(t)
	foreign := domain.Tenant{ID: id.New(), Name: "Foreign", Timezone: "Asia/Shanghai", CreatedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertTenant(ctx, tx, foreign) }); err != nil {
		t.Fatal(err)
	}
	run := domain.TransportRun{ID: id.New(), TenantID: foreign.ID, State: "planned", RouteJSON: "[]", Version: 1, CreatedAt: f.Store.Now()}
	if err := f.Store.InsertTransport(context.Background(), run, nil); err != nil {
		t.Fatal(err)
	}
	_, _, err := f.Store.FindTransport(context.Background(), f.Tenant.ID, run.ID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("foreign run err=%v", err)
	}
}
