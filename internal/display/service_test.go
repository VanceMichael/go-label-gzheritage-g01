package display_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/display"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"sync"
	"testing"
)

func TestDisplayAssignmentRequiresInstallingOrOpenExhibition(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	svc := display.New(f.Store)
	if _, err := svc.Assign(context.Background(), f.Tenant.ID, f.Exhibition.ID, f.Case.ID, a.ID, f.User.ID); !errors.Is(err, domain.ErrState) {
		t.Fatalf("assignment=%v", err)
	}
	if _, err := f.Store.Exec(context.Background(), "UPDATE exhibitions SET state='installing' WHERE id=?", f.Exhibition.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Assign(context.Background(), f.Tenant.ID, f.Exhibition.ID, f.Case.ID, a.ID, f.User.ID); err != nil {
		t.Fatal(err)
	}
}
func TestDisplayReleaseRestoresCaseAndArtifact(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	if _, err := f.Store.Exec(context.Background(), "UPDATE exhibitions SET state='installing' WHERE id=?", f.Exhibition.ID); err != nil {
		t.Fatal(err)
	}
	svc := display.New(f.Store)
	assignment, err := svc.Assign(context.Background(), f.Tenant.ID, f.Exhibition.ID, f.Case.ID, a.ID, f.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Release(context.Background(), f.Tenant.ID, assignment.ID); err != nil {
		t.Fatal(err)
	}
	var caseState, artifactState string
	f.Store.QueryRow(context.Background(), "SELECT state FROM display_cases WHERE id=?", f.Case.ID).Scan(&caseState)
	f.Store.QueryRow(context.Background(), "SELECT state FROM artifacts WHERE id=?", a.ID).Scan(&artifactState)
	if caseState != "available" || artifactState != "received" {
		t.Fatalf("case=%s artifact=%s", caseState, artifactState)
	}
}
func TestConcurrentDisplayClaimsHaveOneWinner(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	b := f.Artifact(t, "received")
	if _, err := f.Store.Exec(context.Background(), "UPDATE exhibitions SET state='open' WHERE id=?", f.Exhibition.ID); err != nil {
		t.Fatal(err)
	}
	svc := display.New(f.Store)
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, artifact := range []domain.Artifact{a, b} {
		wg.Add(1)
		go func(x domain.Artifact) {
			defer wg.Done()
			_, err := svc.Assign(context.Background(), f.Tenant.ID, f.Exhibition.ID, f.Case.ID, x.ID, f.User.ID)
			errs <- err
		}(artifact)
	}
	wg.Wait()
	close(errs)
	wins, conflicts := 0, 0
	for err := range errs {
		if err == nil {
			wins++
		} else if errors.Is(err, domain.ErrCapacity) || errors.Is(err, domain.ErrConflict) {
			conflicts++
		} else {
			t.Fatalf("unexpected=%v", err)
		}
	}
	if wins != 1 || conflicts != 1 {
		t.Fatalf("wins=%d conflicts=%d", wins, conflicts)
	}
}
func TestDisplayTransferRetainsAssignmentWhenDestinationUnavailable(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	f.Store.Exec(context.Background(), "UPDATE exhibitions SET state='installing' WHERE id=?", f.Exhibition.ID)
	svc := display.New(f.Store)
	assignment, err := svc.Assign(context.Background(), f.Tenant.ID, f.Exhibition.ID, f.Case.ID, a.ID, f.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	f.Store.Exec(context.Background(), "INSERT INTO display_cases(id,venue_id,code,capacity,environment_class,state,version) VALUES('blocked',?,?,1,'stable','occupied',1)", f.Venue.ID, "B-01")
	err = svc.Transfer(context.Background(), f.Tenant.ID, assignment.ID, "blocked", f.User.ID, f.Store.Now())
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("transfer=%v", err)
	}
	got, _ := f.Store.FindAssignment(context.Background(), f.Tenant.ID, assignment.ID)
	if got.CaseID != f.Case.ID {
		t.Fatalf("case moved to=%s", got.CaseID)
	}
}
