package conservation

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"strings"
)

type RiskLevel string

const (
	RiskLow      RiskLevel = "low"
	RiskModerate RiskLevel = "moderate"
	RiskHigh     RiskLevel = "high"
	RiskCritical RiskLevel = "critical"
)

type Assessment struct {
	Level          RiskLevel
	Reasons        []string
	RequiresVault  bool
	RequiresEscort bool
}

func Assess(sensitivity, material, condition string) Assessment {
	a := Assessment{Level: RiskLow}
	sensitivity = strings.ToLower(sensitivity)
	material = strings.ToLower(material)
	condition = strings.ToLower(condition)
	if sensitivity == "critical" || condition == "fragile" {
		a.Level = RiskCritical
		a.RequiresVault = true
		a.RequiresEscort = true
		a.Reasons = append(a.Reasons, "fragile or critical artifact")
	}
	if a.Level != RiskCritical && (sensitivity == "high" || material == "organic") {
		a.Level = RiskHigh
		a.RequiresEscort = true
		a.Reasons = append(a.Reasons, "sensitive material")
	}
	if condition == "unstable" {
		a.Level = RiskHigh
		a.Reasons = append(a.Reasons, "unstable condition")
	}
	if len(a.Reasons) == 0 {
		a.Reasons = []string{"standard handling"}
	}
	return a
}
func ValidatePlan(a Assessment, environment string, escort bool) error {
	if a.RequiresVault && environment != "vault" {
		return fmt.Errorf("%w: critical work requires vault", domain.ErrForbidden)
	}
	if a.RequiresEscort && !escort {
		return fmt.Errorf("%w: escort required", domain.ErrForbidden)
	}
	return nil
}
func Merge(a, b Assessment) Assessment {
	out := a
	if rank(b.Level) > rank(out.Level) {
		out.Level = b.Level
	}
	out.RequiresVault = out.RequiresVault || b.RequiresVault
	out.RequiresEscort = out.RequiresEscort || b.RequiresEscort
	out.Reasons = append(append([]string{}, out.Reasons...), b.Reasons...)
	return out
}
func rank(v RiskLevel) int {
	switch v {
	case RiskCritical:
		return 4
	case RiskHigh:
		return 3
	case RiskModerate:
		return 2
	default:
		return 1
	}
}
