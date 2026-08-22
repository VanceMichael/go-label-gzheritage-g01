package incident_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestIncidentLookupDoesNotCrossMuseumBoundary(t *testing.T) {
	f := testsupport.New(t)
	foreign := domain.Tenant{ID: id.New(), Name: "Foreign", Timezone: "Asia/Shanghai", CreatedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertTenant(ctx, tx, foreign) }); err != nil {
		t.Fatal(err)
	}
	i := domain.Incident{ID: id.New(), TenantID: foreign.ID, Kind: "damage", Severity: "high", State: domain.IncidentOpen, Description: "foreign", OpenedBy: "foreign", Version: 1, CreatedAt: f.Store.Now()}
	if err := f.Store.InsertIncident(context.Background(), i); err != nil {
		t.Fatal(err)
	}
	_, err := f.Store.FindIncident(context.Background(), f.Tenant.ID, i.ID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("foreign incident err=%v", err)
	}
}
