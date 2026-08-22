package exhibition_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/exhibition"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestArchiveWaitsForResolvedIncidentClosure(t *testing.T) {
	f := testsupport.New(t)
	if _, err := f.Store.Exec(context.Background(), "UPDATE exhibitions SET state='closing' WHERE id=?", f.Exhibition.ID); err != nil {
		t.Fatal(err)
	}
	i := domain.Incident{ID: "resolved-event", TenantID: f.Tenant.ID, ExhibitionID: f.Exhibition.ID, Kind: "humidity", Severity: "high", State: domain.IncidentResolved, Description: "reviewed", OpenedBy: f.User.ID, Version: 1, CreatedAt: f.Store.Now()}
	if err := f.Store.InsertIncident(context.Background(), i); err != nil {
		t.Fatal(err)
	}
	_, err := exhibition.New(f.Store).Archive(context.Background(), f.Tenant.ID, f.Exhibition.ID, f.User.ID, "archive")
	if !errors.Is(err, domain.ErrState) {
		t.Fatalf("archive err=%v", err)
	}
}
