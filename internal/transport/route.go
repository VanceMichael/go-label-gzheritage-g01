package transport

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"strings"
)

type Stop struct {
	Sequence                       int
	Name, Kind                     string
	TemperatureMin, TemperatureMax float64
}
type Route struct {
	Stops          []Stop
	RequiresEscort bool
}

func ValidateRoute(r Route) error {
	if len(r.Stops) < 2 {
		return fmt.Errorf("%w: route needs two stops", domain.ErrInvalid)
	}
	for n, s := range r.Stops {
		if s.Sequence != n+1 || strings.TrimSpace(s.Name) == "" {
			return fmt.Errorf("%w: route sequence", domain.ErrInvalid)
		}
		if s.TemperatureMax < s.TemperatureMin {
			return fmt.Errorf("%w: temperature range", domain.ErrInvalid)
		}
	}
	return nil
}
func NextStop(r Route, current int) (Stop, error) {
	if err := ValidateRoute(r); err != nil {
		return Stop{}, err
	}
	if current < 0 || current >= len(r.Stops) {
		return Stop{}, domain.ErrState
	}
	return r.Stops[current], nil
}
func SealMatches(expected, provided string) error {
	if expected == "" || provided == "" || expected != provided {
		return domain.ErrConflict
	}
	return nil
}
func RouteProgress(r Route, confirmed map[int]bool) int {
	progress := 0
	for progress < len(r.Stops)-1 && confirmed[progress+1] {
		progress++
	}
	if progress > 0 {
		return progress + 1
	}
	return progress
}
