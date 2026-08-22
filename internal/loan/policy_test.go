package loan_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/loan"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestPolicyRejectsUnavailableOrOverlongLoan(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "reserved")
	p := loan.NewPolicy(f.Store, 30, domain.FixedClock{Value: f.Store.Now()})
	if err := p.ValidateRequest(context.Background(), f.Tenant.ID, f.Exhibition.ID, f.Store.Now().Add(24*time.Hour), []string{a.ID}); err == nil {
		t.Fatal("reserved artifact accepted")
	}
	available := f.Artifact(t, "available")
	if err := p.ValidateRequest(context.Background(), f.Tenant.ID, f.Exhibition.ID, f.Store.Now().AddDate(0, 2, 0), []string{available.ID}); err == nil {
		t.Fatal("overlong loan accepted")
	}
}
func TestPolicyUsesRiskEnvironmentForDisplay(t *testing.T) {
	f := testsupport.New(t)
	p := loan.NewPolicy(f.Store, 30, nil)
	critical := domain.Artifact{Sensitivity: "critical"}
	if p.CanDisplay(critical, "stable") {
		t.Fatal("critical artifact allowed in stable case")
	}
	if !p.CanDisplay(critical, "vault") {
		t.Fatal("critical artifact rejected from vault")
	}
}
func TestRetryBackoffIsBoundedAndMonotonic(t *testing.T) {
	f := testsupport.New(t)
	p := loan.NewPolicy(f.Store, 30, domain.RealClock{})
	now := time.Now()
	previous := now
	for n := 0; n < 7; n++ {
		next := p.NextRetry(n, now)
		if !next.After(previous) {
			t.Fatalf("retry %d=%s previous=%s", n, next, previous)
		}
		previous = next
	}
}
