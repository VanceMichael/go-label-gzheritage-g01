package exhibition_test

import (
	"github.com/VanceMichael/gzheritage/internal/exhibition"
	"testing"
)

func TestExhibitionReadinessRequiresCompleteLoanSet(t *testing.T) {
	err := exhibition.CheckEligibility(exhibition.Eligibility{Approved: true, VenueReady: true, InsuranceReady: true, LoanReady: false})
	if err == nil {
		t.Fatal("exhibition without complete loans marked eligible")
	}
}
