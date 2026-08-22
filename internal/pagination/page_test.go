package pagination_test

import (
	"github.com/VanceMichael/gzheritage/internal/pagination"
	"testing"
)

func TestParseClampsOnlyValidRanges(t *testing.T) {
	allowed := map[string]bool{"created_at": true, "title": true}
	cases := []struct {
		limit, offset, sort, dir string
		want                     int
		ok                       bool
	}{{"10", "2", "title", "asc", 10, true}, {"", "", "", "", 50, true}, {"101", "", "title", "", 0, false}, {"x", "", "title", "", 0, false}, {"10", "-1", "title", "", 0, false}, {"10", "", "unknown", "", 0, false}}
	for _, tc := range cases {
		got, err := pagination.Parse(tc.limit, tc.offset, tc.sort, tc.dir, allowed)
		if (tc.ok && err != nil) || (!tc.ok && err == nil) {
			t.Fatalf("case=%+v err=%v", tc, err)
		}
		if tc.ok && got.Limit != tc.want {
			t.Fatalf("got=%+v", got)
		}
	}
}
func TestClampProtectsDownstreamSQLBounds(t *testing.T) {
	for _, in := range []pagination.Request{{Limit: 0, Offset: -1}, {Limit: 999, Offset: 4}, {Limit: 5, Offset: 2}} {
		got := pagination.Clamp(in)
		if got.Limit < 1 || got.Limit > 100 || got.Offset < 0 {
			t.Fatalf("got=%+v", got)
		}
	}
}
