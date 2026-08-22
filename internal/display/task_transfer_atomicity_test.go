package display_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/display"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestTransferConflictKeepsOriginalDisplayCaseOccupied(t *testing.T) {
	f := testsupport.New(t)
	if _, err := f.Store.Exec(context.Background(), "UPDATE exhibitions SET state='installing' WHERE id=?", f.Exhibition.ID); err != nil {
		t.Fatal(err)
	}
	a := f.Artifact(t, "received")
	assignment, err := display.New(f.Store).Assign(context.Background(), f.Tenant.ID, f.Exhibition.ID, f.Case.ID, a.ID, f.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Store.Exec(context.Background(), "INSERT INTO display_cases(id,venue_id,code,capacity,environment_class,state,version) VALUES('blocked',?,?,1,'stable','occupied',1)", f.Venue.ID, "B"); err != nil {
		t.Fatal(err)
	}
	err = display.New(f.Store).Transfer(context.Background(), f.Tenant.ID, assignment.ID, "blocked", f.User.ID, f.Store.Now())
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("transfer err=%v", err)
	}
	var state string
	f.Store.QueryRow(context.Background(), "SELECT state FROM display_cases WHERE id=?", f.Case.ID).Scan(&state)
	if state != "occupied" {
		t.Fatalf("original case=%s", state)
	}
}
