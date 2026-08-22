package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"testing"
	"time"
)

func open(t *testing.T) *sqlite.Store {
	t.Helper()
	s, err := sqlite.Open(t.TempDir()+"/data.db", domain.FixedClock{Value: time.Date(2026, 8, 23, 8, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}
func TestMigrationCreatesRelatedTablesAndIsRestartSafe(t *testing.T) {
	path := t.TempDir() + "/data.db"
	s, err := sqlite.Open(path, domain.RealClock{})
	if err != nil {
		t.Fatal(err)
	}
	h, err := s.Health(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if h.MigrationVersion != 2 {
		t.Fatalf("migration=%d", h.MigrationVersion)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = sqlite.Open(path, domain.RealClock{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var n int
	if err := s.QueryRow(context.Background(), "SELECT COUNT(*) FROM schema_migrations").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("migration rows=%d", n)
	}
}
func TestTransactionRollbackLeavesNoPartialTenant(t *testing.T) {
	s := open(t)
	tenant := domain.Tenant{ID: id.New(), Name: "Rollback Museum", Timezone: "Asia/Shanghai", CreatedAt: s.Now()}
	err := s.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		if err := s.InsertTenant(ctx, tx, tenant); err != nil {
			return err
		}
		return errors.New("forced downstream failure")
	})
	if err == nil {
		t.Fatal("expected rollback")
	}
	var n int
	if err := s.QueryRow(context.Background(), "SELECT COUNT(*) FROM tenants WHERE id=?", tenant.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("tenant survived rollback: %d", n)
	}
}
func TestForeignKeysRejectOrphanArtifact(t *testing.T) {
	s := open(t)
	a := domain.Artifact{ID: id.New(), TenantID: id.New(), InventoryCode: "orphan", Title: "Unknown", Sensitivity: "low", OwnerName: "none", State: "available", Version: 1, CreatedAt: s.Now()}
	if err := s.InsertArtifact(context.Background(), a); err == nil {
		t.Fatal("orphan artifact accepted")
	}
}
func TestFindArtifactPreservesTenantBoundary(t *testing.T) {
	s := open(t)
	tenant := domain.Tenant{ID: id.New(), Name: "A", Timezone: "Asia/Shanghai", CreatedAt: s.Now()}
	if err := s.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return s.InsertTenant(ctx, tx, tenant) }); err != nil {
		t.Fatal(err)
	}
	a := domain.Artifact{ID: id.New(), TenantID: tenant.ID, InventoryCode: "A-1", Title: "Artifact", Sensitivity: "low", OwnerName: "A", State: "available", Version: 1, CreatedAt: s.Now()}
	if err := s.InsertArtifact(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	if _, err := s.FindArtifact(context.Background(), id.New(), a.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("cross tenant lookup=%v", err)
	}
	got, err := s.FindArtifact(context.Background(), tenant.ID, a.ID)
	if err != nil || got.InventoryCode != "A-1" {
		t.Fatalf("got=%+v err=%v", got, err)
	}
}
func TestConditionalArtifactStateUpdateRejectsStaleVersion(t *testing.T) {
	s := open(t)
	tenant := domain.Tenant{ID: id.New(), Name: "A", Timezone: "Asia/Shanghai", CreatedAt: s.Now()}
	s.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return s.InsertTenant(ctx, tx, tenant) })
	a := domain.Artifact{ID: id.New(), TenantID: tenant.ID, InventoryCode: "A-2", Title: "Artifact", Sensitivity: "low", OwnerName: "A", State: "available", Version: 1, CreatedAt: s.Now()}
	s.InsertArtifact(context.Background(), a)
	err := s.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		return s.SetArtifactState(ctx, tx, tenant.ID, a.ID, "available", "reserved", "", 2, s.Now())
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("err=%v", err)
	}
}
