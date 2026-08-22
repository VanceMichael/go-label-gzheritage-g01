package display

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"sort"
)

type Layout struct {
	Version int64
	Items   []domain.DisplayAssignment
}

func ValidateLayout(l Layout) error {
	if l.Version < 1 || len(l.Items) == 0 {
		return domain.ErrInvalid
	}
	cases := map[string]string{}
	artifacts := map[string]string{}
	for _, item := range l.Items {
		if item.CaseID == "" || item.ArtifactID == "" {
			return fmt.Errorf("%w: layout item", domain.ErrInvalid)
		}
		if old, ok := cases[item.CaseID]; ok {
			return fmt.Errorf("%w: case %s used by %s and %s", domain.ErrConflict, item.CaseID, old, item.ArtifactID)
		}
		if old, ok := artifacts[item.ArtifactID]; ok {
			return fmt.Errorf("%w: artifact %s used by %s and %s", domain.ErrConflict, item.ArtifactID, old, item.CaseID)
		}
		cases[item.CaseID] = item.ArtifactID
		artifacts[item.ArtifactID] = item.CaseID
	}
	return nil
}
func Ordered(l Layout) []domain.DisplayAssignment {
	out := append([]domain.DisplayAssignment{}, l.Items...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].CaseID < out[j].CaseID })
	return out
}
func SamePlan(a, b Layout) bool {
	if a.Version != b.Version || len(a.Items) != len(b.Items) {
		return false
	}
	am := map[string]string{}
	for _, x := range a.Items {
		am[x.CaseID] = x.ArtifactID
	}
	for _, x := range b.Items {
		if am[x.CaseID] != x.ArtifactID {
			return false
		}
	}
	return true
}
