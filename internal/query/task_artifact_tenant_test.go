package query_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/query"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestArtifactQueryCannotCrossMuseumBoundary(t *testing.T) {
	f := testsupport.New(t)
	foreign := domain.Tenant{ID: id.New(), Name: "Foreign", Timezone: "Asia/Shanghai", CreatedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertTenant(ctx, tx, foreign) }); err != nil {
		t.Fatal(err)
	}
	a := domain.Artifact{ID: id.New(), TenantID: foreign.ID, InventoryCode: "F", Title: "Foreign", Sensitivity: "low", OwnerName: "Foreign", State: "available", Version: 1, CreatedAt: f.Store.Now()}
	if err := f.Store.InsertArtifact(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	_, err := query.New(f.Store).Artifact(context.Background(), f.Tenant.ID, a.ID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("cross tenant artifact err=%v", err)
	}
}
