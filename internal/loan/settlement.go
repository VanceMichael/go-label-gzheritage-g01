package loan

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"sort"
	"time"
)

type SettlementLine struct {
	ArtifactID, Result, Note string
	At                       time.Time
}
type Settlement struct {
	LoanID   string
	Lines    []SettlementLine
	SignedBy string
	SignedAt time.Time
}

func ValidateSettlement(s Settlement) error {
	if s.LoanID == "" || s.SignedBy == "" || s.SignedAt.IsZero() {
		return domain.ErrInvalid
	}
	if len(s.Lines) == 0 {
		return fmt.Errorf("%w: no settlement lines", domain.ErrInvalid)
	}
	seen := map[string]bool{}
	for _, line := range s.Lines {
		if line.ArtifactID == "" || seen[line.ArtifactID] {
			return fmt.Errorf("%w: duplicate settlement artifact", domain.ErrInvalid)
		}
		if line.Result != "accepted" && line.Result != "damage" && line.Result != "missing" {
			return fmt.Errorf("%w: unsupported settlement result", domain.ErrInvalid)
		}
		seen[line.ArtifactID] = true
	}
	return nil
}
func SortSettlement(s Settlement) Settlement {
	out := s
	out.Lines = append([]SettlementLine{}, s.Lines...)
	sort.SliceStable(out.Lines, func(i, j int) bool { return out.Lines[i].ArtifactID < out.Lines[j].ArtifactID })
	return out
}
func HasDamage(s Settlement) bool {
	for _, line := range s.Lines {
		if line.Result == "damage" || line.Result == "missing" {
			return true
		}
	}
	return false
}
func CompleteSettlement(s Settlement, now time.Time) error {
	if err := ValidateSettlement(s); err != nil {
		return err
	}
	if now.Before(s.SignedAt) {
		return fmt.Errorf("%w: signed in future", domain.ErrInvalid)
	}
	return nil
}
