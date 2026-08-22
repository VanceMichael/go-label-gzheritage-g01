package exhibition

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"time"
)

type Milestone struct {
	Name  string
	At    time.Time
	Actor string
}
type Readiness struct {
	Milestones                 []Milestone
	OpenIncidents, ActiveLoans int
}

func BuildReadiness(r Readiness) map[string]any {
	return map[string]any{"milestones": len(r.Milestones), "open_incidents": r.OpenIncidents, "active_loans": r.ActiveLoans, "ready": r.OpenIncidents == 0 && r.ActiveLoans == 0 && len(r.Milestones) >= 3}
}
func ValidateMilestones(ms []Milestone) error {
	if len(ms) < 3 {
		return fmt.Errorf("%w: three milestones required", domain.ErrInvalid)
	}
	var previous time.Time
	for _, m := range ms {
		if m.Name == "" || m.Actor == "" || m.At.IsZero() {
			return domain.ErrInvalid
		}
		if !previous.IsZero() && m.At.Before(previous) {
			return domain.ErrConflict
		}
		previous = m.At
	}
	return nil
}
func CanPublish(state domain.ExhibitionState, r Readiness) error {
	if state != domain.ExhibitionInstalling {
		return domain.ErrState
	}
	if r.OpenIncidents > 0 || r.ActiveLoans == 0 {
		return fmt.Errorf("%w: readiness checks incomplete", domain.ErrState)
	}
	return nil
}
