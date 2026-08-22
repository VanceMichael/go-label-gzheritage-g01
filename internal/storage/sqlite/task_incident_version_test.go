package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestIncidentTransitionRejectsStaleVersion(t *testing.T) {
	f := testsupport.New(t)
	i := domain.Incident{ID: "stale-incident", TenantID: f.Tenant.ID, Kind: "damage", Severity: "high", State: domain.IncidentOpen, Description: "stale", OpenedBy: f.User.ID, Version: 2, CreatedAt: f.Store.Now()}
	if err := f.Store.InsertIncident(context.Background(), i); err != nil {
		t.Fatal(err)
	}
	err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		return f.Store.TransitionIncident(ctx, tx, i, domain.IncidentInvestigating, f.User.ID, f.Store.Now())
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale transition err=%v", err)
	}
}
