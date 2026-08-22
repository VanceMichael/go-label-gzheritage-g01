package sqlite_test

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestIncidentListRemainsTenantScoped(t *testing.T) {
	f := testsupport.New(t)
	foreign := domain.Tenant{ID: id.New(), Name: "Foreign", Timezone: "Asia/Shanghai", CreatedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertTenant(ctx, tx, foreign) }); err != nil {
		t.Fatal(err)
	}
	local := domain.Incident{ID: "local-list", TenantID: f.Tenant.ID, Kind: "humidity", Severity: "low", State: domain.IncidentOpen, Description: "local", OpenedBy: f.User.ID, Version: 1, CreatedAt: f.Store.Now()}
	other := local
	other.ID = "foreign-list"
	other.TenantID = foreign.ID
	if err := f.Store.InsertIncident(context.Background(), local); err != nil {
		t.Fatal(err)
	}
	if err := f.Store.InsertIncident(context.Background(), other); err != nil {
		t.Fatal(err)
	}
	items, err := f.Store.ListIncidents(context.Background(), f.Tenant.ID, "", 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.TenantID != f.Tenant.ID {
			t.Fatalf("foreign incident=%+v", item)
		}
	}
}
