package sqlite_test

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestArtifactOpenIncidentCheckDoesNotUseForeignTenantIncident(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	foreign := domain.Incident{ID: "foreign-incident", TenantID: "foreign", ArtifactID: a.ID, Kind: "damage", Severity: "high", State: domain.IncidentOpen, Description: "foreign", OpenedBy: "foreign", Version: 1, CreatedAt: f.Store.Now()}
	if _, err := f.Store.Exec(context.Background(), "INSERT INTO tenants(id,name,timezone,created_at) VALUES('foreign','Foreign','Asia/Shanghai',?)", f.Store.Now()); err != nil {
		t.Fatal(err)
	}
	if err := f.Store.InsertIncident(context.Background(), foreign); err != nil {
		t.Fatal(err)
	}
	var open bool
	err := f.Store.WithReadSnapshot(context.Background(), func(ctx *sql.Tx) error {
		var inner error
		open, inner = f.Store.ArtifactHasOpenIncidents(context.Background(), ctx, f.Tenant.ID, a.ID)
		return inner
	})
	if err != nil {
		t.Fatal(err)
	}
	if open {
		t.Fatal("foreign incident blocked local artifact")
	}
}
