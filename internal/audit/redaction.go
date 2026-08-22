package audit

import (
	"github.com/VanceMichael/gzheritage/internal/domain"
	"strings"
)

var sensitiveKeys = []string{"password", "token", "secret", "authorization"}

func RedactDetails(details map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range details {
		lower := strings.ToLower(k)
		hidden := false
		for _, key := range sensitiveKeys {
			if strings.Contains(lower, key) {
				hidden = true
				break
			}
		}
		if hidden {
			out[k] = "[REDACTED]"
		} else {
			out[k] = v
		}
	}
	return out
}
func AllowedObjectType(v string) bool {
	switch v {
	case "exhibition", "loan", "artifact", "incident", "transport", "conservation", "display_case":
		return true
	default:
		return false
	}
}
func PublicEvent(e domain.AuditEvent) domain.AuditEvent {
	e.DetailsJSON = "{}"
	e.ActorID = ""
	return e
}
