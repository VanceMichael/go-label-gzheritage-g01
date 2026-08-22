package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestAssignmentLookupDoesNotCrossTenant(t *testing.T) {
	f := testsupport.New(t)
	foreign := domain.Tenant{ID: id.New(), Name: "Foreign", Timezone: "Asia/Shanghai", CreatedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertTenant(ctx, tx, foreign) }); err != nil {
		t.Fatal(err)
	}
	v := domain.Venue{ID: id.New(), TenantID: foreign.ID, Name: "Foreign Hall", Timezone: "Asia/Shanghai", Status: "active", CreatedAt: f.Store.Now()}
	if err := f.Store.InsertVenue(context.Background(), v); err != nil {
		t.Fatal(err)
	}
	c := domain.DisplayCase{ID: id.New(), VenueID: v.ID, Code: "F-1", Capacity: 1, EnvironmentClass: "stable", State: "available", Version: 1}
	if err := f.Store.InsertCase(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	e := domain.Exhibition{ID: id.New(), TenantID: foreign.ID, Title: "Foreign", State: domain.ExhibitionInstalling, Version: 1, OpensAt: f.Store.Now(), ClosesAt: f.Store.Now().Add(time.Hour), CreatedBy: "foreign", CreatedAt: f.Store.Now(), UpdatedAt: f.Store.Now()}
	if err := f.Store.InsertExhibition(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	a := domain.DisplayAssignment{ID: id.New(), ExhibitionID: e.ID, CaseID: c.ID, ArtifactID: "artifact", State: "active", AssignedBy: "foreign", Version: 1, AssignedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertAssignment(ctx, tx, a) }); err != nil {
		t.Fatal(err)
	}
	_, err := f.Store.FindAssignment(context.Background(), f.Tenant.ID, a.ID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("foreign assignment err=%v", err)
	}
}
