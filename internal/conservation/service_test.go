package conservation_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/conservation"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestInspectionLeaseHasSingleCurrentOwner(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	svc := conservation.New(f.Store)
	c, err := svc.Open(context.Background(), f.Tenant.ID, a.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	first, err := svc.Claim(context.Background(), f.Tenant.ID, c.ID, "conservator-a", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if first.LeaseToken == "" {
		t.Fatal("missing lease token")
	}
	if _, err := svc.Claim(context.Background(), f.Tenant.ID, c.ID, "conservator-b", time.Hour); !errors.Is(err, domain.ErrLeaseHeld) {
		t.Fatalf("second claim=%v", err)
	}
}
func TestCompletingInspectionUpdatesArtifactAndClearsLease(t *testing.T) {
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
	done, err := svc.Complete(context.Background(), f.Tenant.ID, c.ID, "conservator", claimed.LeaseToken)
	if err != nil {
		t.Fatal(err)
	}
	if done.State != "completed" {
		t.Fatalf("case=%s", done.State)
	}
	var state string
	f.Store.QueryRow(context.Background(), "SELECT state FROM artifacts WHERE id=?", a.ID).Scan(&state)
	if state != "conserved" {
		t.Fatalf("artifact=%s", state)
	}
	var token sql.NullString
	f.Store.QueryRow(context.Background(), "SELECT lease_token FROM conservation_cases WHERE id=?", c.ID).Scan(&token)
	if token.Valid {
		t.Fatalf("lease remains=%s", token.String)
	}
}
func TestExpiredLeaseCanBeClaimedByAnotherConservator(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	svc := conservation.New(f.Store)
	c, _ := svc.Open(context.Background(), f.Tenant.ID, a.ID, "")
	_, err := svc.Claim(context.Background(), f.Tenant.ID, c.ID, "old", -time.Second)
	if err != nil {
		t.Fatal(err)
	}
	current, err := svc.Claim(context.Background(), f.Tenant.ID, c.ID, "new", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if current.AssignedTo != "new" {
		t.Fatalf("owner=%s", current.AssignedTo)
	}
}
