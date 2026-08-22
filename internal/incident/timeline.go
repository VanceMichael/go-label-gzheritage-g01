package incident

import (
	"github.com/VanceMichael/gzheritage/internal/domain"
	"sort"
	"time"
)

type TimelineEntry struct {
	IncidentID, State, Actor, Note string
	At                             time.Time
	Evidence                       []string
}

func NormalizeTimeline(entries []TimelineEntry) []TimelineEntry {
	out := append([]TimelineEntry{}, entries...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].At.Equal(out[j].At) {
			return out[i].State < out[j].State
		}
		return out[i].At.Before(out[j].At)
	})
	return out
}
func TimelineComplete(entries []TimelineEntry) bool {
	if len(entries) < 3 {
		return false
	}
	states := map[string]bool{}
	for _, e := range entries {
		states[e.State] = true
	}
	return states["investigating"] && states["resolved"] && states["closed"]
}
func LatestEvidence(entries []TimelineEntry) []string {
	ordered := NormalizeTimeline(entries)
	if len(ordered) == 0 {
		return nil
	}
	return append([]string{}, ordered[len(ordered)-1].Evidence...)
}
func ExceedsDeadline(opened, now time.Time, deadline time.Duration) bool {
	return now.After(opened.Add(deadline))
}

var _ = domain.IncidentClosed
