package operations_test

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/operations"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestLocationRepairDoesNotModifyAnotherMuseum(t *testing.T) {
	f := testsupport.New(t)
	foreign := domain.Tenant{ID: id.New(), Name: "Foreign", Timezone: "Asia/Shanghai", CreatedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertTenant(ctx, tx, foreign) }); err != nil {
		t.Fatal(err)
	}
	foreignArtifact := domain.Artifact{ID: id.New(), TenantID: foreign.ID, InventoryCode: "F-1", Title: "Foreign", Sensitivity: "low", OwnerName: "Foreign", State: "on_display", CurrentLocation: "case-x", Version: 1, CreatedAt: f.Store.Now()}
	if err := f.Store.InsertArtifact(context.Background(), foreignArtifact); err != nil {
		t.Fatal(err)
	}
	changed, err := operations.New(f.Store).RepairStaleLocations(context.Background(), f.Tenant.ID)
	if err != nil {
		t.Fatal(err)
	}
	if changed != 0 {
		t.Fatalf("changed=%d", changed)
	}
	var state, location string
	f.Store.QueryRow(context.Background(), "SELECT state,current_location FROM artifacts WHERE id=?", foreignArtifact.ID).Scan(&state, &location)
	if state != "on_display" || location != "case-x" {
		t.Fatalf("foreign artifact=%s/%s", state, location)
	}
}
