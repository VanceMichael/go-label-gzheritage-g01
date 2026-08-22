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

func TestOpenIncidentLookupRequiresArtifactAndTenantOwnership(t *testing.T) {
	f := testsupport.New(t)
	foreign := domain.Tenant{ID: id.New(), Name: "Foreign", Timezone: "Asia/Shanghai", CreatedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertTenant(ctx, tx, foreign) }); err != nil {
		t.Fatal(err)
	}
	a := f.Artifact(t, "received")
	other := domain.Incident{ID: "foreign-open", TenantID: foreign.ID, ArtifactID: a.ID, Kind: "damage", Severity: "high", State: domain.IncidentOpen, Description: "foreign", OpenedBy: "foreign", Version: 1, CreatedAt: f.Store.Now()}
	if err := f.Store.InsertIncident(context.Background(), other); err != nil {
		t.Fatal(err)
	}
	var got domain.Incident
	err := f.Store.WithReadSnapshot(context.Background(), func(tx *sql.Tx) error {
		var inner error
		got, inner = f.Store.FindOpenIncidentForArtifact(context.Background(), tx, f.Tenant.ID, a.ID)
		return inner
	})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("foreign incident err=%v got=%+v", err, got)
	}
}
