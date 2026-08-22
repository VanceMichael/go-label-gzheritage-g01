package venue

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"sort"
	"time"
)

type Inspection struct {
	CaseID, Inspector, Result, Note string
	At                              time.Time
	Readings                        []Reading
}

func (i Inspection) Validate(envelope Envelope) error {
	if i.CaseID == "" || i.Inspector == "" || i.Result == "pass" && i.Note == "" || i.At.IsZero() {
		return domain.ErrInvalid
	}
	for _, reading := range i.Readings {
		if err := ValidateReading(envelope, reading); err != nil && i.Result == "pass" {
			return err
		}
	}
	return nil
}
func Consolidate(inspections []Inspection) Inspection {
	out := Inspection{}
	if len(inspections) == 0 {
		return out
	}
	sorted := append([]Inspection{}, inspections...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].At.Before(sorted[j].At) })
	out = sorted[len(sorted)-1]
	out.Readings = []Reading{}
	for _, i := range sorted {
		out.Readings = append(out.Readings, i.Readings...)
	}
	return out
}
func Passable(i Inspection) error {
	if i.Result != "pass" {
		return fmt.Errorf("%w: inspection result %s", domain.ErrState, i.Result)
	}
	return nil
}
func ReadingWindow(readings []Reading, from, to int64) []Reading {
	out := []Reading{}
	for _, r := range readings {
		if r.At >= from && r.At < to {
			out = append(out, r)
		}
	}
	return out
}
