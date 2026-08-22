package testsupport

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"testing"
	"time"
)

type Fixture struct {
	Store      *sqlite.Store
	Tenant     domain.Tenant
	User       domain.User
	Venue      domain.Venue
	Case       domain.DisplayCase
	Exhibition domain.Exhibition
	Artifacts  []domain.Artifact
}

func New(t *testing.T) *Fixture {
	t.Helper()
	path := t.TempDir() + "/test.db"
	store, err := sqlite.Open(path, domain.FixedClock{Value: time.Date(2026, 8, 23, 8, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	f := &Fixture{Store: store, Tenant: domain.Tenant{ID: id.New(), Name: "Test Museum", Timezone: "Asia/Shanghai", CreatedAt: store.Now()}, User: domain.User{ID: id.New(), TenantID: "", Email: "curator@example.test", DisplayName: "Curator", Role: domain.RoleCurator, Active: true, CreatedAt: store.Now()}}
	if err := store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		f.User.TenantID = f.Tenant.ID
		if err := store.InsertTenant(ctx, tx, f.Tenant); err != nil {
			return err
		}
		return store.InsertUser(ctx, tx, f.User, "unused")
	}); err != nil {
		t.Fatal(err)
	}
	f.Venue = domain.Venue{ID: id.New(), TenantID: f.Tenant.ID, Name: "Main Hall", Timezone: "Asia/Shanghai", Status: "active", CreatedAt: store.Now()}
	if err := store.InsertVenue(context.Background(), f.Venue); err != nil {
		t.Fatal(err)
	}
	f.Case = domain.DisplayCase{ID: id.New(), VenueID: f.Venue.ID, Code: "A-01", Capacity: 1, EnvironmentClass: "stable", State: "available", Version: 1}
	if err := store.InsertCase(context.Background(), f.Case); err != nil {
		t.Fatal(err)
	}
	f.Exhibition = domain.Exhibition{ID: id.New(), TenantID: f.Tenant.ID, Title: "Guangzhou History", VenueID: f.Venue.ID, State: domain.ExhibitionApproved, Version: 1, OpensAt: store.Now().Add(time.Hour), ClosesAt: store.Now().Add(24 * time.Hour), CreatedBy: f.User.ID, CreatedAt: store.Now(), UpdatedAt: store.Now()}
	if err := store.InsertExhibition(context.Background(), f.Exhibition); err != nil {
		t.Fatal(err)
	}
	return f
}
func (f *Fixture) Artifact(t *testing.T, state string) domain.Artifact {
	t.Helper()
	a := domain.Artifact{ID: id.New(), TenantID: f.Tenant.ID, InventoryCode: "GZ-" + id.New()[:8], Title: "Bronze Seal", Sensitivity: "medium", OwnerName: "Test Museum", State: state, Version: 1, CreatedAt: f.Store.Now()}
	if err := f.Store.InsertArtifact(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	f.Artifacts = append(f.Artifacts, a)
	return a
}
func (f *Fixture) Loan(t *testing.T, artifacts []domain.Artifact) domain.LoanRequest {
	t.Helper()
	l := domain.LoanRequest{ID: id.New(), TenantID: f.Tenant.ID, ExhibitionID: f.Exhibition.ID, LenderName: "Lender", State: domain.LoanRequested, DueAt: f.Store.Now().Add(48 * time.Hour), IdempotencyKey: id.New(), Version: 1, CreatedAt: f.Store.Now(), UpdatedAt: f.Store.Now()}
	items := make([]domain.LoanItem, len(artifacts))
	for n, a := range artifacts {
		items[n] = domain.LoanItem{ID: id.New(), LoanID: l.ID, ArtifactID: a.ID, State: "pending", SequenceNo: n + 1}
	}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertLoan(ctx, tx, l, items) }); err != nil {
		t.Fatal(err)
	}
	return l
}
func MustErrorIs(t *testing.T, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("error=%v, want %v", err, target)
	}
}
