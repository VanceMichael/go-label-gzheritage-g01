package incident_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/incident"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestIncidentRequiresEvidenceBeforeClose(t *testing.T) {
	f := testsupport.New(t)
	svc := incident.New(f.Store)
	i, err := svc.Open(context.Background(), f.Tenant.ID, f.Exhibition.ID, "", "humidity", "high", "dry case", f.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Transition(context.Background(), f.Tenant.ID, i.ID, domain.IncidentInvestigating, f.User.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Transition(context.Background(), f.Tenant.ID, i.ID, domain.IncidentResolved, f.User.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Transition(context.Background(), f.Tenant.ID, i.ID, domain.IncidentClosed, f.User.ID, nil); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("close without evidence=%v", err)
	}
}
func TestIncidentClosureStoresEvidenceAndActor(t *testing.T) {
	f := testsupport.New(t)
	svc := incident.New(f.Store)
	i, _ := svc.Open(context.Background(), f.Tenant.ID, f.Exhibition.ID, "", "seal", "critical", "seal mismatch", f.User.ID)
	svc.Transition(context.Background(), f.Tenant.ID, i.ID, domain.IncidentInvestigating, f.User.ID, nil)
	svc.Transition(context.Background(), f.Tenant.ID, i.ID, domain.IncidentResolved, f.User.ID, nil)
	closed, err := svc.Transition(context.Background(), f.Tenant.ID, i.ID, domain.IncidentClosed, f.User.ID, []string{"object://photo/1"})
	if err != nil {
		t.Fatal(err)
	}
	if closed.State != domain.IncidentClosed {
		t.Fatalf("state=%s", closed.State)
	}
	var n int
	if err := f.Store.QueryRow(context.Background(), "SELECT COUNT(*) FROM incident_evidence WHERE incident_id=?", i.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("evidence=%d", n)
	}
}
func TestIncidentCannotSkipInvestigation(t *testing.T) {
	f := testsupport.New(t)
	svc := incident.New(f.Store)
	i, _ := svc.Open(context.Background(), f.Tenant.ID, f.Exhibition.ID, "", "damage", "high", "scratch", f.User.ID)
	_, err := svc.Transition(context.Background(), f.Tenant.ID, i.ID, domain.IncidentResolved, f.User.ID, nil)
	if !errors.Is(err, domain.ErrState) {
		t.Fatalf("skip err=%v", err)
	}
}
