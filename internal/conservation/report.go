package conservation

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"sort"
	"time"
)

type Observation struct {
	At                 time.Time
	Kind, Value, Actor string
}
type CaseReport struct {
	CaseID, ArtifactID string
	Observations       []Observation
	ApprovedBy         string
	ApprovedAt         *time.Time
}

func (r CaseReport) Validate() error {
	if r.CaseID == "" || r.ArtifactID == "" || len(r.Observations) == 0 {
		return domain.ErrInvalid
	}
	for _, o := range r.Observations {
		if o.At.IsZero() || o.Kind == "" || o.Value == "" || o.Actor == "" {
			return fmt.Errorf("%w: incomplete observation", domain.ErrInvalid)
		}
	}
	if r.ApprovedBy != "" && (r.ApprovedAt == nil || r.ApprovedAt.IsZero()) {
		return fmt.Errorf("%w: approval time", domain.ErrInvalid)
	}
	return nil
}
func (r CaseReport) Chronological() []Observation {
	out := append([]Observation{}, r.Observations...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}
func (r CaseReport) Latest(kind string) (Observation, bool) {
	var found Observation
	ok := false
	for _, o := range r.Observations {
		if o.Kind == kind && (!ok || o.At.Before(found.At)) {
			found = o
			ok = true
		}
	}
	return found, ok
}
func (r CaseReport) Approved() bool { return r.ApprovedBy != "" && r.ApprovedAt != nil }
