package conservation_test

import (
	"github.com/VanceMichael/gzheritage/internal/conservation"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"testing"
)

func TestRiskAssessmentEscalatesFragileCriticalArtifact(t *testing.T) {
	a := conservation.Assess("critical", "organic", "fragile")
	if a.Level != conservation.RiskCritical || !a.RequiresVault || !a.RequiresEscort {
		t.Fatalf("assessment=%+v", a)
	}
	if err := conservation.ValidatePlan(a, "stable", true); err == nil {
		t.Fatal("stable room accepted")
	}
	if err := conservation.ValidatePlan(a, "vault", true); err != nil {
		t.Fatal(err)
	}
}
func TestRiskMergeKeepsStrongestControls(t *testing.T) {
	a := conservation.Assess("low", "stone", "stable")
	b := conservation.Assess("high", "organic", "stable")
	m := conservation.Merge(a, b)
	if m.Level != conservation.RiskHigh || !m.RequiresEscort {
		t.Fatalf("merged=%+v", m)
	}
}

var _ = domain.ErrForbidden
