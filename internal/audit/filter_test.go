package audit_test

import (
	"github.com/VanceMichael/gzheritage/internal/audit"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"testing"
	"time"
)

func TestAuditFilterMatchesActionAndTimeWindow(t *testing.T) {
	at := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	e := domain.AuditEvent{Action: "loan.approve", ObjectType: "loan", Outcome: "success", CreatedAt: at}
	from := at.Add(-time.Hour)
	to := at.Add(time.Hour)
	f := audit.Filter{Action: "loan.approve", ObjectType: "loan", Outcome: "success", From: &from, To: &to, Limit: 20}
	if err := f.Validate(); err != nil || !f.Matches(e) {
		t.Fatalf("err=%v match=%v", err, f.Matches(e))
	}
	f.Action = "incident.close"
	if f.Matches(e) {
		t.Fatal("wrong action matched")
	}
}
func TestAuditRedactionRemovesSecrets(t *testing.T) {
	out := audit.RedactDetails(map[string]any{"password": "secret", "token": "abc", "description": "visible"})
	if out["password"] != "[REDACTED]" || out["description"] != "visible" {
		t.Fatalf("out=%v", out)
	}
	if !audit.AllowedObjectType("loan") || audit.AllowedObjectType("password") {
		t.Fatal("object policy")
	}
}
