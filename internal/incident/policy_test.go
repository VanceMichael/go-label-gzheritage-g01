package incident_test

import (
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/incident"
	"testing"
	"time"
)

func TestEscalationPlanMatchesSeverity(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	critical := incident.PlanEscalation("critical", now)
	if critical.Owner != "security-lead" || len(critical.Channels) != 3 || !critical.Deadline.Equal(now.Add(15*time.Minute)) {
		t.Fatalf("critical=%+v", critical)
	}
	normal := incident.PlanEscalation("low", now)
	if normal.Owner != "venue-duty" || len(normal.Channels) != 1 {
		t.Fatalf("normal=%+v", normal)
	}
}
func TestClosureRequiresResolvedEvidenceAndActor(t *testing.T) {
	i := domain.Incident{State: domain.IncidentInvestigating}
	if err := incident.ValidateClosure(i, []string{"photo"}, "operator"); err == nil {
		t.Fatal("investigating incident closed")
	}
	i.State = domain.IncidentResolved
	if err := incident.ValidateClosure(i, nil, "operator"); err == nil {
		t.Fatal("no evidence accepted")
	}
	if err := incident.ValidateClosure(i, []string{"photo"}, ""); err == nil {
		t.Fatal("empty actor accepted")
	}
	if err := incident.ValidateClosure(i, []string{"photo"}, "operator"); err != nil {
		t.Fatal(err)
	}
}
