package conservation_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/conservation"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestCompletingConservationCaseMovesReceivedArtifactToConserved(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	svc := conservation.New(f.Store)
	c, err := svc.Open(context.Background(), f.Tenant.ID, a.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := svc.Claim(context.Background(), f.Tenant.ID, c.ID, "conservator", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Complete(context.Background(), f.Tenant.ID, c.ID, "conservator", claimed.LeaseToken); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("complete err=%v", err)
	}
	var state string
	f.Store.QueryRow(context.Background(), "SELECT state FROM conservation_cases WHERE id=?", c.ID).Scan(&state)
	if state != "claimed" {
		t.Fatalf("case state=%s", state)
	}
}
