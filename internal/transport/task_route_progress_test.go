package transport_test

import (
	"github.com/VanceMichael/gzheritage/internal/transport"
	"testing"
)

func TestTransportProgressCountsOnlyConfirmedHandoffs(t *testing.T) {
	route := transport.Route{Stops: []transport.Stop{{Sequence: 1, Name: "lender"}, {Sequence: 2, Name: "carrier"}, {Sequence: 3, Name: "museum"}}}
	if got := transport.RouteProgress(route, map[int]bool{1: true}); got != 1 {
		t.Fatalf("progress=%d", got)
	}
}
