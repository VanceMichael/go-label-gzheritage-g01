package transport_test

import (
	"github.com/VanceMichael/gzheritage/internal/transport"
	"testing"
)

func TestRouteExecutionStartsAtFirstStop(t *testing.T) {
	route := transport.Route{Stops: []transport.Stop{{Sequence: 1, Name: "lender"}, {Sequence: 2, Name: "carrier"}}}
	stop, err := transport.NextStop(route, 0)
	if err != nil {
		t.Fatal(err)
	}
	if stop.Sequence != 1 || stop.Name != "lender" {
		t.Fatalf("stop=%+v", stop)
	}
}
