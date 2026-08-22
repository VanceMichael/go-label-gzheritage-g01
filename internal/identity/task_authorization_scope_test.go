package identity_test

import (
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/identity"
	"testing"
)

func TestAuditorCannotPerformOperationalWrites(t *testing.T) {
	for _, action := range []string{"loan.write", "incident.write", "conservation.write", "exhibition.write"} {
		if identity.Allowed(domain.RoleAuditor, action) {
			t.Fatalf("auditor allowed %s", action)
		}
	}
	if !identity.Allowed(domain.RoleAuditor, "audit.read") {
		t.Fatal("auditor lost audit access")
	}
}
