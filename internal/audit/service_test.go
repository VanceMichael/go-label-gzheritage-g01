package audit_test

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/audit"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestTimelineReturnsTenantScopedEvents(t *testing.T) {
	f := testsupport.New(t)
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		for n := 0; n < 3; n++ {
			if err := f.Store.AddAudit(ctx, tx, domain.AuditEvent{ID: fmt.Sprintf("event-%d", n), TenantID: f.Tenant.ID, RequestID: "req", Action: "read", ObjectType: "artifact", ObjectID: "x", Outcome: "success", DetailsJSON: "{}", CreatedAt: f.Store.Now()}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	events, err := audit.New(f.Store).Timeline(context.Background(), f.Tenant.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 {
		t.Fatalf("events=%d", len(events))
	}
}
func TestTimelineHonorsCancelledContext(t *testing.T) {
	f := testsupport.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := audit.New(f.Store).Timeline(ctx, f.Tenant.ID, 10); err == nil {
		t.Fatal("cancelled query succeeded")
	}
}
