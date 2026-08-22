package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/conservation"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestConservationCaseLookupRejectsForeignTenant(t *testing.T) {
	f := testsupport.New(t)
	foreign := domain.Tenant{ID: id.New(), Name: "Foreign", Timezone: "Asia/Shanghai", CreatedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertTenant(ctx, tx, foreign) }); err != nil {
		t.Fatal(err)
	}
	a := f.Artifact(t, "received")
	c := domain.ConservationCase{ID: id.New(), TenantID: foreign.ID, ArtifactID: a.ID, State: "open", Version: 1, OpenedAt: f.Store.Now()}
	if err := f.Store.InsertConservation(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	_, err := conservation.New(f.Store).Claim(context.Background(), f.Tenant.ID, c.ID, "operator", time.Hour)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("foreign case err=%v", err)
	}
}
