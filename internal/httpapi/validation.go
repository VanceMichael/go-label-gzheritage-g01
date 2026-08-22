package httpapi

import (
	"net/http"
	"strings"
)

func headerRequired(r *http.Request, name string) bool {
	return strings.TrimSpace(r.Header.Get(name)) != ""
}
func methodAllowed(r *http.Request, methods ...string) bool {
	for _, m := range methods {
		if r.Method == m {
			return true
		}
	}
	return false
}
