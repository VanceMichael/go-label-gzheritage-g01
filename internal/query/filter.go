package query

import (
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/pagination"
	"net/url"
	"strings"
)

type ArtifactFilter struct {
	State, Sensitivity, Text string
	Page                     pagination.Request
}

func ParseArtifactFilter(values url.Values) (ArtifactFilter, error) {
	allowed := map[string]bool{"created_at": true, "inventory_code": true, "title": true}
	page, err := pagination.Parse(values.Get("limit"), values.Get("offset"), values.Get("sort"), values.Get("direction"), allowed)
	if err != nil {
		return ArtifactFilter{}, err
	}
	return ArtifactFilter{State: strings.TrimSpace(values.Get("state")), Sensitivity: strings.TrimSpace(values.Get("sensitivity")), Text: strings.TrimSpace(values.Get("q")), Page: page}, nil
}
func MatchArtifact(a domain.Artifact, f ArtifactFilter) bool {
	if f.State != "" && a.State != f.State {
		return false
	}
	if f.Sensitivity != "" && a.Sensitivity != f.Sensitivity {
		return false
	}
	if f.Text != "" && !strings.Contains(strings.ToLower(a.Title), strings.ToLower(f.Text)) && !strings.Contains(strings.ToLower(a.InventoryCode), strings.ToLower(f.Text)) {
		return false
	}
	return true
}
