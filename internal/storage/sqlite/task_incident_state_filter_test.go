package sqlite_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestIncidentListStateFilterReturnsOnlyOpenIncidents(t *testing.T) {
	f := testsupport.New(t)
	open := domain.Incident{ID: "open-state", TenantID: f.Tenant.ID, Kind: "damage", Severity: "high", State: domain.IncidentOpen, Description: "open", OpenedBy: f.User.ID, Version: 1, CreatedAt: f.Store.Now()}
	closed := open
	closed.ID = "closed-state"
	closed.State = domain.IncidentClosed
	if err := f.Store.InsertIncident(context.Background(), open); err != nil {
		t.Fatal(err)
	}
	if err := f.Store.InsertIncident(context.Background(), closed); err != nil {
		t.Fatal(err)
	}
	items, err := f.Store.ListIncidents(context.Background(), f.Tenant.ID, "open", 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != open.ID {
		t.Fatalf("items=%+v", items)
	}
}
