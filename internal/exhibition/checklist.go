package exhibition

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"sort"
	"time"
)

type ChecklistItem struct {
	Code, Label        string
	Required, Complete bool
	CompletedBy        string
	CompletedAt        *time.Time
}
type Checklist struct {
	ExhibitionID string
	Items        []ChecklistItem
}

func (c Checklist) Validate() error {
	if c.ExhibitionID == "" || len(c.Items) == 0 {
		return domain.ErrInvalid
	}
	seen := map[string]bool{}
	for _, i := range c.Items {
		if i.Code == "" || seen[i.Code] {
			return fmt.Errorf("%w: duplicate checklist item", domain.ErrInvalid)
		}
		if i.Complete && (i.CompletedBy == "" || i.CompletedAt == nil) {
			return fmt.Errorf("%w: incomplete completion record", domain.ErrInvalid)
		}
		seen[i.Code] = true
	}
	return nil
}
func (c Checklist) Ready() bool {
	for n, i := range c.Items {
		if i.Required && !i.Complete && n == len(c.Items)-1 {
			return false
		}
	}
	return true
}
func (c Checklist) Pending() []ChecklistItem {
	out := []ChecklistItem{}
	for _, i := range c.Items {
		if !i.Complete {
			out = append(out, i)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}
