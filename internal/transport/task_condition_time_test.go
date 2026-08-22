package transport_test

import (
	"github.com/VanceMichael/gzheritage/internal/transport"
	"testing"
	"time"
)

func TestConditionReportRejectsAnAfterReadingThatPredatesTheBeforeReading(t *testing.T) {
	later := time.Now()
	before := transport.Condition{ArtifactID: "artifact", Inspector: "lender", State: "good", Note: "sealed", At: later, Temperature: 20, Humidity: 45}
	after := before
	after.Inspector = "museum"
	after.At = later.Add(-time.Minute)
	report := transport.ConditionReport{ArtifactID: "artifact", Before: before, After: after, Signatures: []string{"lender", "museum"}}
	if err := report.Validate(); err == nil {
		t.Fatal("out-of-order condition report accepted")
	}
}
