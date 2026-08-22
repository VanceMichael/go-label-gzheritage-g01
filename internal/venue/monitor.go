package venue

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"sort"
	"time"
)

type Alert struct {
	VenueID, CaseID, Kind string
	At                    time.Time
	Severity              string
}

func BuildAlerts(venueID, caseID string, envelope Envelope, readings []Reading, at time.Time) []Alert {
	out := []Alert{}
	for _, reading := range readings {
		if reading.Temperature < envelope.MinTemperature || reading.Temperature > envelope.MaxTemperature {
			out = append(out, Alert{VenueID: venueID, CaseID: caseID, Kind: "temperature", At: at, Severity: "high"})
		}
		if reading.Humidity < envelope.MinHumidity || reading.Humidity > envelope.MaxHumidity {
			out = append(out, Alert{VenueID: venueID, CaseID: caseID, Kind: "humidity", At: at, Severity: "high"})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Kind < out[j].Kind })
	return out
}
func ValidateAlert(a Alert) error {
	if a.VenueID == "" || a.CaseID == "" || a.Kind == "" || a.At.IsZero() {
		return domain.ErrInvalid
	}
	if a.Severity != "low" && a.Severity != "high" && a.Severity != "critical" {
		return fmt.Errorf("%w: severity", domain.ErrInvalid)
	}
	return nil
}
func DeduplicateAlerts(alerts []Alert) []Alert {
	seen := map[string]bool{}
	out := []Alert{}
	for _, a := range alerts {
		key := a.VenueID + "|" + a.CaseID + "|" + a.Kind
		if !seen[key] {
			seen[key] = true
			out = append(out, a)
		}
	}
	return out
}

func AlertWindow(alerts []Alert, from, to time.Time) []Alert {
	out := []Alert{}
	for _, alert := range alerts {
		if !alert.At.Before(from) && alert.At.Before(to) {
			out = append(out, alert)
		}
	}
	return out
}

func HighestSeverity(alerts []Alert) string {
	best := ""
	for _, alert := range alerts {
		if severityRank(alert.Severity) > severityRank(best) {
			best = alert.Severity
		}
	}
	return best
}

func severityRank(value string) int {
	switch value {
	case "critical":
		return 3
	case "high":
		return 2
	case "low":
		return 1
	default:
		return 0
	}
}

func GroupByKind(alerts []Alert) map[string][]Alert {
	groups := map[string][]Alert{}
	for _, alert := range alerts {
		groups[alert.Kind] = append(groups[alert.Kind], alert)
	}
	return groups
}

func NeedsImmediateClosure(alerts []Alert) bool {
	for _, alert := range alerts {
		if alert.Severity == "critical" {
			return true
		}
	}
	return false
}

func CountSeverity(alerts []Alert, severity string) int {
	count := 0
	for _, alert := range alerts {
		if alert.Severity == severity {
			count++
		}
	}
	return count
}

func IsRepeated(alerts []Alert, kind string, threshold int) bool {
	if threshold < 1 {
		return false
	}
	return CountKind(alerts, kind) >= threshold
}

func CountKind(alerts []Alert, kind string) int {
	count := 0
	for _, alert := range alerts {
		if alert.Kind == kind {
			count++
		}
	}
	return count
}

func AnyCritical(alerts []Alert) bool { return CountSeverity(alerts, "critical") > 0 }

func MonitorName() string { return "venue-environment" }
