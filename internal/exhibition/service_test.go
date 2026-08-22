package exhibition_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/exhibition"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestExhibitionTransitionRejectsOpenIncidentAtArchive(t *testing.T) {
	f := testsupport.New(t)
	inc := domain.Incident{ID: "incident-1", TenantID: f.Tenant.ID, ExhibitionID: f.Exhibition.ID, Kind: "humidity", Severity: "high", State: domain.IncidentOpen, Description: "too dry", OpenedBy: f.User.ID, Version: 1, CreatedAt: f.Store.Now()}
	if err := f.Store.InsertIncident(context.Background(), inc); err != nil {
		t.Fatal(err)
	}
	svc := exhibition.New(f.Store)
	_, err := svc.Archive(context.Background(), f.Tenant.ID, f.Exhibition.ID, f.User.ID, "req")
	if !errors.Is(err, domain.ErrState) {
		t.Fatalf("archive err=%v", err)
	}
	got, err := f.Store.FindExhibition(context.Background(), f.Tenant.ID, f.Exhibition.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != domain.ExhibitionApproved {
		t.Fatalf("state changed to %s", got.State)
	}
}
func TestExhibitionLifecyclePersistsAudit(t *testing.T) {
	f := testsupport.New(t)
	svc := exhibition.New(f.Store)
	for _, target := range []domain.ExhibitionState{domain.ExhibitionInstalling, domain.ExhibitionOpen} {
		if _, err := svc.Transition(context.Background(), f.Tenant.ID, f.Exhibition.ID, target, f.User.ID, "request"); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := f.Store.QueryRow(context.Background(), "SELECT COUNT(*) FROM audit_events WHERE tenant_id=?", f.Tenant.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("audit=%d", n)
	}
}
func TestExhibitionTransitionUsesVersionConflict(t *testing.T) {
	f := testsupport.New(t)
	e, err := f.Store.FindExhibition(context.Background(), f.Tenant.ID, f.Exhibition.ID)
	if err != nil {
		t.Fatal(err)
	}
	err = f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		return f.Store.TransitionExhibition(ctx, tx, f.Tenant.ID, e.ID, e.State, domain.ExhibitionInstalling, 0, f.Store.Now())
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale transition=%v", err)
	}
}
func TestPlannerRollsBackEarlierLayoutItems(t *testing.T) {
	f := testsupport.New(t)
	second := f.Artifact(t, "received")
	first := f.Artifact(t, "received")
	assign := domain.DisplayAssignment{ID: "assignment-1", ExhibitionID: f.Exhibition.ID, CaseID: f.Case.ID, ArtifactID: first.ID, State: "planned", AssignedBy: f.User.ID, Version: 1, AssignedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertAssignment(ctx, tx, assign) }); err != nil {
		t.Fatal(err)
	}
	planner := exhibition.NewPlanner(f.Store)
	err := planner.ApplyLayout(context.Background(), f.Tenant.ID, f.Exhibition.ID, f.User.ID, "req", []exhibition.LayoutItem{{Assignment: assign, EnvironmentOK: true}, {Assignment: domain.DisplayAssignment{ID: "missing", ExhibitionID: f.Exhibition.ID, CaseID: f.Case.ID, ArtifactID: second.ID}, EnvironmentOK: false}})
	if err == nil {
		t.Fatal("expected environment failure")
	}
	var state string
	if err := f.Store.QueryRow(context.Background(), "SELECT state FROM display_assignments WHERE id=?", "assignment-1").Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "planned" {
		t.Fatalf("partial layout state=%s", state)
	}
}
func TestArchiveWithoutLoansOrIncidentsRequiresClosingState(t *testing.T) {
	f := testsupport.New(t)
	svc := exhibition.New(f.Store)
	_, err := svc.Archive(context.Background(), f.Tenant.ID, f.Exhibition.ID, f.User.ID, "req")
	if !errors.Is(err, domain.ErrState) {
		t.Fatalf("archive from draft-like state=%v", err)
	}
}
