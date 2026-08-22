package artifact

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"sort"
	"time"
)

type HistoryEntry struct {
	State, Location, Actor, Reason string
	At                             time.Time
	Version                        int64
}

func ValidateHistory(entries []HistoryEntry) error {
	if len(entries) == 0 {
		return domain.ErrInvalid
	}
	copyEntries := append([]HistoryEntry{}, entries...)
	sort.SliceStable(copyEntries, func(i, j int) bool { return copyEntries[i].At.Before(copyEntries[j].At) })
	for n, e := range copyEntries {
		if e.State == "" || e.Actor == "" {
			return fmt.Errorf("%w: incomplete history", domain.ErrInvalid)
		}
		if n > 0 && e.Version <= copyEntries[n-1].Version {
			return fmt.Errorf("%w: history version", domain.ErrConflict)
		}
	}
	return nil
}
func CurrentLocation(entries []HistoryEntry) string {
	if len(entries) == 0 {
		return ""
	}
	latest := entries[0]
	for _, e := range entries[1:] {
		if e.At.After(latest.At) {
			latest = e
		}
	}
	return latest.Location
}
func NeedsConditionReview(entries []HistoryEntry) bool {
	for _, e := range entries {
		if e.State == "received" || e.State == "returning" {
			return true
		}
	}
	return false
}
