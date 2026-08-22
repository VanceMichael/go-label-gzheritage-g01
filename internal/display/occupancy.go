package display

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"time"
)

type Occupancy struct {
	CaseID, ArtifactID, ExhibitionID string
	Since                            time.Time
	ReleasedAt                       *time.Time
}

func (o Occupancy) Active() bool { return o.CaseID != "" && o.ArtifactID != "" && o.ReleasedAt == nil }
func (o Occupancy) Validate(now time.Time) error {
	if o.CaseID == "" || o.ArtifactID == "" || o.ExhibitionID == "" || o.Since.IsZero() {
		return domain.ErrInvalid
	}
	if o.ReleasedAt != nil && o.ReleasedAt.Before(o.Since) {
		return fmt.Errorf("%w: release before assignment", domain.ErrInvalid)
	}
	if o.Since.After(now) {
		return fmt.Errorf("%w: assignment is in future", domain.ErrInvalid)
	}
	return nil
}
func MergeOccupancies(values []Occupancy) map[string]Occupancy {
	out := map[string]Occupancy{}
	for _, o := range values {
		if old, ok := out[o.CaseID]; !ok || o.Since.Before(old.Since) {
			out[o.CaseID] = o
		}
	}
	return out
}
