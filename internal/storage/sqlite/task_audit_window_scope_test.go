package sqlite_test

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestAuditWindowStaysInsideTenant(t *testing.T) {
	f := testsupport.New(t)
	now := f.Store.Now()
	if _, err := f.Store.Exec(context.Background(), "INSERT INTO tenants(id,name,timezone,created_at) VALUES('foreign','Foreign','Asia/Shanghai',?)", now); err != nil {
		t.Fatal(err)
	}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		if err := f.Store.AddAudit(ctx, tx, domain.AuditEvent{ID: "local-window", TenantID: f.Tenant.ID, RequestID: "local", Action: "read", ObjectType: "loan", ObjectID: "local", Outcome: "success", DetailsJSON: "{}", CreatedAt: now}); err != nil {
			return err
		}
		return f.Store.AddAudit(ctx, tx, domain.AuditEvent{ID: "foreign-window", TenantID: "foreign", RequestID: "foreign", Action: "read", ObjectType: "loan", ObjectID: "foreign", Outcome: "success", DetailsJSON: "{}", CreatedAt: now.Add(time.Minute)})
	}); err != nil {
		t.Fatal(err)
	}
	items, err := f.Store.AuditWindow(context.Background(), sqlite.EventWindow{Tenant: f.Tenant.ID, From: now.Add(-time.Hour), To: now.Add(time.Hour), Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.TenantID != f.Tenant.ID {
			t.Fatalf("foreign audit=%+v", item)
		}
	}
}
