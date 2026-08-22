package transport_test

import (
	"github.com/VanceMichael/gzheritage/internal/transport"
	"testing"
	"time"
)

func TestConditionReportNeedsBothLenderAndMuseumSignatures(t *testing.T) {
	at := time.Now()
	before := transport.Condition{ArtifactID: "artifact", Inspector: "lender", State: "good", Note: "sealed", At: at, Temperature: 20, Humidity: 45}
	after := before
	after.Inspector = "museum"
	after.At = at.Add(time.Minute)
	report := transport.ConditionReport{ArtifactID: "artifact", Before: before, After: after, Signatures: []string{"lender"}}
	if err := report.Validate(); err == nil {
		t.Fatal("single signature accepted")
	}
}
