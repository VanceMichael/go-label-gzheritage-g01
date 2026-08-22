package sqlite_test

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestAuditTimelineStaysWithinRequestedMuseum(t *testing.T) {
	f := testsupport.New(t)
	foreign := domain.Tenant{ID: id.New(), Name: "Lender Museum", Timezone: "Asia/Shanghai", CreatedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertTenant(ctx, tx, foreign) }); err != nil {
		t.Fatal(err)
	}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		if err := f.Store.AddAudit(ctx, tx, domain.AuditEvent{ID: "local-event", TenantID: f.Tenant.ID, RequestID: "local", Action: "loan.read", ObjectType: "loan", ObjectID: "local-loan", Outcome: "success", DetailsJSON: "{}", CreatedAt: f.Store.Now()}); err != nil {
			return err
		}
		return f.Store.AddAudit(ctx, tx, domain.AuditEvent{ID: "foreign-event", TenantID: foreign.ID, RequestID: "foreign", Action: "loan.read", ObjectType: "loan", ObjectID: "foreign-loan", Outcome: "success", DetailsJSON: "{}", CreatedAt: f.Store.Now().Add(time.Second)})
	}); err != nil {
		t.Fatal(err)
	}
	events, err := f.Store.ListAudit(context.Background(), f.Tenant.ID, 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range events {
		if event.TenantID != f.Tenant.ID {
			t.Fatalf("foreign event returned: %+v", event)
		}
	}
}
