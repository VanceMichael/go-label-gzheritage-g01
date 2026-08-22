package incident_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/incident"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestClosingResolvedIncidentRequiresEvidence(t *testing.T) {
	f := testsupport.New(t)
	svc := incident.New(f.Store)
	i, _ := svc.Open(context.Background(), f.Tenant.ID, f.Exhibition.ID, "", "damage", "high", "scratch", f.User.ID)
	svc.Transition(context.Background(), f.Tenant.ID, i.ID, domain.IncidentInvestigating, f.User.ID, nil)
	svc.Transition(context.Background(), f.Tenant.ID, i.ID, domain.IncidentResolved, f.User.ID, nil)
	if _, err := svc.Transition(context.Background(), f.Tenant.ID, i.ID, domain.IncidentClosed, f.User.ID, nil); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("close without evidence err=%v", err)
	}
}
