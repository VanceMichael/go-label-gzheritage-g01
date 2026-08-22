package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestResolvedIncidentIsStillReturnedUntilClosed(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	i := domain.Incident{ID: "resolved-open-chain", TenantID: f.Tenant.ID, ArtifactID: a.ID, Kind: "damage", Severity: "high", State: domain.IncidentResolved, Description: "reviewed", OpenedBy: f.User.ID, Version: 1, CreatedAt: f.Store.Now()}
	if err := f.Store.InsertIncident(context.Background(), i); err != nil {
		t.Fatal(err)
	}
	var got domain.Incident
	err := f.Store.WithReadSnapshot(context.Background(), func(tx *sql.Tx) error {
		var inner error
		got, inner = f.Store.FindOpenIncidentForArtifact(context.Background(), tx, f.Tenant.ID, a.ID)
		return inner
	})
	if err != nil {
		t.Fatal(err)
	}
	if errors.Is(err, domain.ErrNotFound) || got.ID != i.ID {
		t.Fatalf("incident=%+v err=%v", got, err)
	}
}
