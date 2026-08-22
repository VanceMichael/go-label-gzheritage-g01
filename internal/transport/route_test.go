package transport_test

import (
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/transport"
	"testing"
)

func TestRouteRequiresContiguousStopsAndSafeTemperature(t *testing.T) {
	r := transport.Route{Stops: []transport.Stop{{Sequence: 1, Name: "Lender", Kind: "origin", TemperatureMin: 18, TemperatureMax: 24}, {Sequence: 2, Name: "Museum", Kind: "destination", TemperatureMin: 18, TemperatureMax: 24}}}
	if err := transport.ValidateRoute(r); err != nil {
		t.Fatal(err)
	}
	r.Stops[1].Sequence = 3
	if err := transport.ValidateRoute(r); err == nil {
		t.Fatal("gap accepted")
	}
	r.Stops[1].Sequence = 2
	r.Stops[1].TemperatureMin = 25
	if err := transport.ValidateRoute(r); err == nil {
		t.Fatal("reversed temperature accepted")
	}
}
func TestRouteProgressStopsAtFirstUnconfirmedHandoff(t *testing.T) {
	r := transport.Route{Stops: []transport.Stop{{Sequence: 1, Name: "a"}, {Sequence: 2, Name: "b"}, {Sequence: 3, Name: "c"}}}
	if got := transport.RouteProgress(r, map[int]bool{1: true, 3: true}); got != 1 {
		t.Fatalf("progress=%d", got)
	}
	if err := transport.SealMatches("seal-a", "seal-b"); err != domain.ErrConflict {
		t.Fatalf("seal=%v", err)
	}
}
