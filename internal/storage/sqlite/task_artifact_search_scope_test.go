package sqlite_test

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestArtifactSearchNeverReturnsAnotherMuseumRecords(t *testing.T) {
	f := testsupport.New(t)
	foreign := domain.Tenant{ID: id.New(), Name: "Other", Timezone: "Asia/Shanghai", CreatedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertTenant(ctx, tx, foreign) }); err != nil {
		t.Fatal(err)
	}
	a := domain.Artifact{ID: id.New(), TenantID: foreign.ID, InventoryCode: "OTHER-1", Title: "Foreign Seal", Sensitivity: "low", OwnerName: "Other", State: "available", Version: 1, CreatedAt: f.Store.Now()}
	if err := f.Store.InsertArtifact(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	items, _, err := f.Store.SearchArtifacts(context.Background(), f.Tenant.ID, sqlite.ArtifactSearch{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.TenantID != f.Tenant.ID {
			t.Fatalf("foreign item=%+v", item)
		}
	}
}
