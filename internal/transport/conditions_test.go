package transport_test

import (
	"github.com/VanceMichael/gzheritage/internal/transport"
	"testing"
	"time"
)

func TestConditionReportRequiresTwoSignedParties(t *testing.T) {
	at := time.Now()
	before := transport.Condition{ArtifactID: "a", Inspector: "lender", State: "good", Note: "sealed", At: at, Temperature: 20, Humidity: 45}
	after := before
	after.Inspector = "museum"
	after.At = at.Add(time.Hour)
	report := transport.ConditionReport{ArtifactID: "a", Before: before, After: after, Signatures: []string{"lender", "museum"}}
	if err := report.Validate(); err != nil {
		t.Fatal(err)
	}
	report.Signatures = nil
	if err := report.Validate(); err == nil {
		t.Fatal("unsigned report accepted")
	}
}
func TestConditionChangeDetectsDamage(t *testing.T) {
	a := transport.Condition{State: "good", Note: "sealed", Temperature: 20, Humidity: 40}
	b := a
	b.State = "damaged"
	if !transport.ConditionChanged(a, b) || !transport.RequiresIncident(a, b) {
		t.Fatal("damage not detected")
	}
}
