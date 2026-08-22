package incident

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"strings"
	"time"
)

type Escalation struct {
	Severity, Owner string
	Deadline        time.Time
	Channels        []string
}

func PlanEscalation(severity string, now time.Time) Escalation {
	severity = strings.ToLower(severity)
	switch severity {
	case "critical":
		return Escalation{Severity: severity, Owner: "security-lead", Deadline: now.Add(15 * time.Minute), Channels: []string{"pager", "phone", "audit"}}
	case "high":
		return Escalation{Severity: severity, Owner: "security-duty", Deadline: now.Add(time.Hour), Channels: []string{"pager", "audit"}}
	default:
		return Escalation{Severity: severity, Owner: "venue-duty", Deadline: now.Add(4 * time.Hour), Channels: []string{"audit"}}
	}
}
func ValidateClosure(i domain.Incident, evidence []string, actor string) error {
	if i.State != domain.IncidentResolved {
		return fmt.Errorf("%w: incident must be resolved", domain.ErrState)
	}
	if len(evidence) == 0 {
		return fmt.Errorf("%w: evidence required", domain.ErrInvalid)
	}
	if actor == "" {
		return domain.ErrForbidden
	}
	return nil
}
func RequiresArchiveBlock(severity string) bool {
	return strings.EqualFold(severity, "critical") || strings.EqualFold(severity, "high")
}
