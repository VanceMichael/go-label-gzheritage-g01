package query_test

import (
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/query"
	"net/url"
	"testing"
)

func TestArtifactFilterParsesPagingAndMatchesText(t *testing.T) {
	v := url.Values{"q": []string{"seal"}, "state": []string{"available"}, "limit": []string{"10"}, "sort": []string{"title"}}
	f, err := query.ParseArtifactFilter(v)
	if err != nil {
		t.Fatal(err)
	}
	a := domain.Artifact{Title: "Bronze Seal", InventoryCode: "A-1", State: "available"}
	if !query.MatchArtifact(a, f) {
		t.Fatal("matching artifact rejected")
	}
	a.State = "reserved"
	if query.MatchArtifact(a, f) {
		t.Fatal("wrong state matched")
	}
}
