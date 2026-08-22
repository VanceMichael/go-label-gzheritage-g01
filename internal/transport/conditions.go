package transport

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"sort"
	"time"
)

type Condition struct {
	ArtifactID, Inspector, State, Note string
	At                                 time.Time
	Temperature, Humidity              float64
}
type ConditionReport struct {
	ArtifactID    string
	Before, After Condition
	Signatures    []string
}

func (c Condition) Validate() error {
	if c.ArtifactID == "" || c.Inspector == "" || c.State == "" || c.Note == "" || c.At.IsZero() {
		return domain.ErrInvalid
	}
	if c.Temperature < 0 || c.Temperature > 50 || c.Humidity < 0 || c.Humidity > 100 {
		return fmt.Errorf("%w: environmental reading", domain.ErrInvalid)
	}
	return nil
}
func (r ConditionReport) Validate() error {
	if r.ArtifactID == "" || r.Before.ArtifactID != r.ArtifactID || r.After.ArtifactID != r.ArtifactID {
		return domain.ErrInvalid
	}
	if err := r.Before.Validate(); err != nil {
		return err
	}
	if err := r.After.Validate(); err != nil {
		return err
	}
	if len(r.Signatures) < 2 {
		return fmt.Errorf("%w: both parties must sign", domain.ErrInvalid)
	}
	if r.After.At.Before(r.Before.At) {
		return domain.ErrConflict
	}
	return nil
}
func SortConditions(values []Condition) []Condition {
	out := append([]Condition{}, values...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}
func ConditionChanged(before, after Condition) bool {
	return before.State != after.State || before.Note != after.Note || before.Temperature != after.Temperature || before.Humidity != after.Humidity
}
func RequiresIncident(before, after Condition) bool {
	return before.State != "" && after.State != "" && (after.State == "damaged" || after.State == "missing")
}
