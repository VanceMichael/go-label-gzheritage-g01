package retention_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/retention"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestIncidentCleanupArchivesOnlyClosedRecords(t *testing.T) {
	f := testsupport.New(t)
	old := f.Store.Now().Add(-400 * 24 * time.Hour)
	i := domain.Incident{ID: "old-closed", TenantID: f.Tenant.ID, Kind: "damage", Severity: "low", State: domain.IncidentClosed, Description: "closed", OpenedBy: f.User.ID, Version: 1, CreatedAt: old, ClosedAt: &old}
	if err := f.Store.InsertIncident(context.Background(), i); err != nil {
		t.Fatal(err)
	}
	count, err := retention.New(f.Store).ArchiveClosedIncidents(context.Background(), f.Tenant.ID, f.Store.Now())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("archived=%d", count)
	}
	var state string
	f.Store.QueryRow(context.Background(), "SELECT state FROM incidents WHERE id=?", i.ID).Scan(&state)
	if state != "archived" {
		t.Fatalf("state=%s", state)
	}
}
