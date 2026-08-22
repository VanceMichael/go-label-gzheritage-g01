package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestFindArtifactRejectsForeignTenant(t *testing.T) {
	f := testsupport.New(t)
	a := domain.Artifact{ID: id.New(), TenantID: "foreign-tenant", InventoryCode: "F-1", Title: "Foreign", Sensitivity: "low", OwnerName: "Foreign", State: "available", Version: 1, CreatedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "INSERT INTO tenants(id,name,timezone,created_at) VALUES(?,?,?,?)", a.TenantID, "Foreign", "Asia/Shanghai", f.Store.Now()); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO artifacts(id,tenant_id,inventory_code,title,sensitivity,owner_name,state,version,created_at) VALUES(?,?,?,?,?,?,?,?,?)", a.ID, a.TenantID, a.InventoryCode, a.Title, a.Sensitivity, a.OwnerName, a.State, a.Version, a.CreatedAt)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	_, err := f.Store.FindArtifact(context.Background(), f.Tenant.ID, a.ID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("foreign artifact err=%v", err)
	}
}
