package domain_test

import (
	"errors"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"testing"
	"time"
)

func TestExhibitionLifecycleAllowsOnlyOperationalOrder(t *testing.T) {
	cases := []struct {
		from, to domain.ExhibitionState
		ok       bool
	}{{domain.ExhibitionDraft, domain.ExhibitionApproved, true}, {domain.ExhibitionApproved, domain.ExhibitionInstalling, true}, {domain.ExhibitionInstalling, domain.ExhibitionOpen, true}, {domain.ExhibitionOpen, domain.ExhibitionClosing, true}, {domain.ExhibitionClosing, domain.ExhibitionArchived, true}, {domain.ExhibitionDraft, domain.ExhibitionOpen, false}, {domain.ExhibitionArchived, domain.ExhibitionOpen, false}, {domain.ExhibitionOpen, domain.ExhibitionApproved, false}}
	for _, tc := range cases {
		if got := tc.from.Next(tc.to); got != tc.ok {
			t.Errorf("%s -> %s = %v", tc.from, tc.to, got)
		}
	}
}
func TestLoanLifecycleRejectsSkippingTransport(t *testing.T) {
	if domain.LoanRequested.Next(domain.LoanReceived) {
		t.Fatal("request must not be received without approval and transport")
	}
	if !domain.LoanApproved.Next(domain.LoanInTransit) {
		t.Fatal("approved loan should enter transport")
	}
	if !domain.LoanInTransit.Next(domain.LoanReceived) {
		t.Fatal("transport should arrive")
	}
	if domain.LoanReturned.Next(domain.LoanReturning) {
		t.Fatal("returned loan must be terminal")
	}
}
func TestIncidentRequiresInvestigationAndResolution(t *testing.T) {
	if domain.IncidentOpen.Next(domain.IncidentClosed) {
		t.Fatal("open incident cannot close directly")
	}
	if !domain.IncidentOpen.Next(domain.IncidentInvestigating) {
		t.Fatal("open incident must be investigated")
	}
	if !domain.IncidentInvestigating.Next(domain.IncidentResolved) {
		t.Fatal("investigation must resolve")
	}
	if !domain.IncidentResolved.Next(domain.IncidentClosed) {
		t.Fatal("resolved incident must close")
	}
}
func TestRoleBoundariesSeparateOperationalResponsibilities(t *testing.T) {
	if domain.RoleCurator.Can("loan.write") {
		t.Fatal("curator must not receive cargo")
	}
	if !domain.RoleRegistrar.Can("loan.write") {
		t.Fatal("registrar should receive cargo")
	}
	if domain.RoleAuditor.Can("incident.write") {
		t.Fatal("auditor cannot alter incident")
	}
	if !domain.RoleAdmin.Can("anything") {
		t.Fatal("admin should have global permission")
	}
}
func TestClockCanRepresentDeterministicBusinessMoment(t *testing.T) {
	want := time.Date(2026, 8, 23, 0, 0, 0, 0, time.UTC)
	if got := (domain.FixedClock{Value: want}).Now(); !got.Equal(want) {
		t.Fatalf("got %s", got)
	}
}
func TestErrorsRemainComparableSentinels(t *testing.T) {
	wrapped := fmt.Errorf("store context: %w", domain.ErrConflict)
	if !errors.Is(wrapped, domain.ErrConflict) {
		t.Fatal("conflict identity was lost")
	}
}
