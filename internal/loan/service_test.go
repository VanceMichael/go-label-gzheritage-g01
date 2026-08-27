package loan_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/loan"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestLoanApprovalReservesEveryArtifact(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "available")
	b := f.Artifact(t, "available")
	l := f.Loan(t, []domain.Artifact{a, b})
	svc := loan.New(f.Store)
	got, err := svc.Approve(context.Background(), f.Tenant.ID, l.ID, f.User.ID, "request")
	if err != nil {
		t.Fatal(err)
	}
	if got.State != domain.LoanApproved {
		t.Fatalf("state=%s", got.State)
	}
	for _, id := range []string{a.ID, b.ID} {
		var state string
		if err := f.Store.QueryRow(context.Background(), "SELECT state FROM artifacts WHERE id=?", id).Scan(&state); err != nil {
			t.Fatal(err)
		}
		if state != "reserved" {
			t.Fatalf("artifact %s=%s", id, state)
		}
	}
}
func TestLoanReceiveBatchIsAllOrNothing(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "available")
	b := f.Artifact(t, "available")
	l := f.Loan(t, []domain.Artifact{a, b})
	svc := loan.New(f.Store)
	if _, err := svc.Approve(context.Background(), f.Tenant.ID, l.ID, f.User.ID, "approve"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Dispatch(context.Background(), f.Tenant.ID, l.ID, f.User.ID, "dispatch"); err != nil {
		t.Fatal(err)
	}
	_, err := svc.ReceiveBatch(context.Background(), f.Tenant.ID, l.ID, f.User.ID, "receive", map[string]string{a.ID: "pass", b.ID: "fail"})
	if !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("receive err=%v", err)
	}
	var state string
	if err := f.Store.QueryRow(context.Background(), "SELECT state FROM artifacts WHERE id=?", a.ID).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "reserved" {
		t.Fatalf("partial receive changed a=%s", state)
	}
}
func TestLoanReturnBlocksOpenArtifactIncident(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	l := f.Loan(t, []domain.Artifact{a})
	if _, err := f.Store.Exec(context.Background(), "UPDATE loan_requests SET state='received' WHERE id=?", l.ID); err != nil {
		t.Fatal(err)
	}
	inc := domain.Incident{ID: "damage-1", TenantID: f.Tenant.ID, ArtifactID: a.ID, Kind: "damage", Severity: "high", State: domain.IncidentOpen, Description: "scratch", OpenedBy: f.User.ID, Version: 1, CreatedAt: f.Store.Now()}
	if err := f.Store.InsertIncident(context.Background(), inc); err != nil {
		t.Fatal(err)
	}
	svc := loan.New(f.Store)
	_, err := svc.Return(context.Background(), f.Tenant.ID, l.ID, f.User.ID, "return")
	if !errors.Is(err, domain.ErrState) {
		t.Fatalf("return err=%v", err)
	}
	var state string
	f.Store.QueryRow(context.Background(), "SELECT state FROM loan_requests WHERE id=?", l.ID).Scan(&state)
	if state != "received" {
		t.Fatalf("loan state=%s", state)
	}
}
func TestLoanIdempotencyRejectsDuplicateCreation(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "available")
	svc := loan.New(f.Store)
	l, err := svc.Create(context.Background(), f.Tenant.ID, f.Exhibition.ID, "Lender", "same-key", f.Store.Now().Add(24*time.Hour), []string{a.ID}, f.User.ID, "req")
	if err != nil {
		t.Fatal(err)
	}
	if l.ID == "" {
		t.Fatal("missing loan id")
	}
	_, err = svc.Create(context.Background(), f.Tenant.ID, f.Exhibition.ID, "Lender", "same-key", f.Store.Now().Add(24*time.Hour), []string{a.ID}, f.User.ID, "retry")
	if !errors.Is(err, domain.ErrAlreadyExists) {
		t.Fatalf("duplicate err=%v", err)
	}
}
func TestLoanStateMachineRejectsReturningRequestedLoan(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "available")
	l := f.Loan(t, []domain.Artifact{a})
	svc := loan.New(f.Store)
	_, err := svc.Return(context.Background(), f.Tenant.ID, l.ID, f.User.ID, "return")
	if !errors.Is(err, domain.ErrState) {
		t.Fatalf("requested return err=%v", err)
	}
}
func TestLoanReturnIgnoresForeignTenantArtifactIncident(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	l := f.Loan(t, []domain.Artifact{a})
	if _, err := f.Store.Exec(context.Background(), "UPDATE loan_requests SET state='received' WHERE id=?", l.ID); err != nil {
		t.Fatal(err)
	}
	// Same artifact_id, but opened by a different (external) museum/tenant.
	foreign := domain.Tenant{ID: id.New(), Name: "Provincial Museum", Timezone: "Asia/Shanghai", CreatedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
		return f.Store.InsertTenant(ctx, tx, foreign)
	}); err != nil {
		t.Fatal(err)
	}
	inc := domain.Incident{ID: "foreign-damage", TenantID: foreign.ID, ArtifactID: a.ID, Kind: "damage", Severity: "high", State: domain.IncidentOpen, Description: "external scratch", OpenedBy: id.New(), Version: 1, CreatedAt: f.Store.Now()}
	if err := f.Store.InsertIncident(context.Background(), inc); err != nil {
		t.Fatal(err)
	}
	svc := loan.New(f.Store)
	got, err := svc.Return(context.Background(), f.Tenant.ID, l.ID, f.User.ID, "return")
	if err != nil {
		t.Fatalf("foreign incident blocked return: %v", err)
	}
	if got.State != domain.LoanReturning {
		t.Fatalf("state=%s", got.State)
	}
}
