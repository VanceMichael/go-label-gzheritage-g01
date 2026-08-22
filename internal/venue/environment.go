package venue

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"math"
)

type Reading struct {
	Temperature, Humidity float64
	At                    int64
}
type Envelope struct{ MinTemperature, MaxTemperature, MinHumidity, MaxHumidity float64 }

func ValidateReading(e Envelope, r Reading) error {
	if r.Temperature < e.MinTemperature || r.Temperature > e.MaxTemperature {
		return fmt.Errorf("%w: temperature", domain.ErrConflict)
	}
	if r.Humidity < e.MinHumidity || r.Humidity > e.MaxHumidity {
		return fmt.Errorf("%w: humidity", domain.ErrConflict)
	}
	return nil
}
func Drift(readings []Reading) float64 {
	if len(readings) < 2 {
		return 0
	}
	first, last := readings[0], readings[len(readings)-1]
	return math.Abs(last.Temperature-first.Temperature) + math.Abs(last.Humidity-first.Humidity)
}
func Stable(readings []Reading, limit float64) bool { return Drift(readings) <= limit }
