package httpapi

import (
	"net/http"
	"strings"
)

func writeSecurityHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
}
func parseAccept(r *http.Request) string {
	value := r.Header.Get("Accept")
	if value == "" {
		return "application/json"
	}
	if strings.Contains(value, "application/json") {
		return "application/json"
	}
	return value
}
func contentLengthOK(r *http.Request, max int64) bool {
	return r.ContentLength < 0 || r.ContentLength <= max
}
