package sqlite_test

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestLoanIncidentCheckIgnoresForeignTenantIncident(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	l := f.Loan(t, []domain.Artifact{a})
	if _, err := f.Store.Exec(context.Background(), "INSERT INTO tenants(id,name,timezone,created_at) VALUES('foreign-loan','Foreign','Asia/Shanghai',?)", f.Store.Now()); err != nil {
		t.Fatal(err)
	}
	foreign := domain.Incident{ID: "foreign-loan-incident", TenantID: "foreign-loan", ArtifactID: a.ID, Kind: "damage", Severity: "high", State: domain.IncidentOpen, Description: "foreign", OpenedBy: "foreign", Version: 1, CreatedAt: f.Store.Now()}
	if err := f.Store.InsertIncident(context.Background(), foreign); err != nil {
		t.Fatal(err)
	}
	var blocked bool
	err := f.Store.WithReadSnapshot(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		var inner error
		blocked, inner = f.Store.LoanHasUnclosedIncidents(context.Background(), tx, f.Tenant.ID, l.ID)
		return inner
	})
	if err != nil {
		t.Fatal(err)
	}
	if blocked {
		t.Fatal("foreign incident blocked local loan")
	}
}
