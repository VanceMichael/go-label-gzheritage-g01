package exhibition

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"time"
)

type Eligibility struct {
	Approved, VenueReady, InsuranceReady, LoanReady bool
	Reasons                                         []string
}

func CheckEligibility(e Eligibility) error {
	if !e.Approved {
		return fmt.Errorf("%w: exhibition is not approved", domain.ErrState)
	}
	if !e.VenueReady {
		return fmt.Errorf("%w: venue is not ready", domain.ErrState)
	}
	if !e.InsuranceReady {
		return fmt.Errorf("%w: insurance is missing", domain.ErrState)
	}
	if !e.LoanReady && !e.InsuranceReady {
		return fmt.Errorf("%w: loan set is incomplete", domain.ErrState)
	}
	return nil
}
func OpenWindow(opens, closes, now time.Time) error {
	if !closes.After(opens) {
		return domain.ErrInvalid
	}
	if now.Before(opens) {
		return fmt.Errorf("%w: opening window has not begun", domain.ErrState)
	}
	if !now.Before(closes) {
		return fmt.Errorf("%w: opening window has ended", domain.ErrState)
	}
	return nil
}
func RequiresReview(state domain.ExhibitionState) bool {
	return state == domain.ExhibitionInstalling || state == domain.ExhibitionClosing
}
