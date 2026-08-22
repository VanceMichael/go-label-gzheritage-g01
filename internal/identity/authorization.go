package identity

import (
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"strings"
)

type Rule struct {
	Action string
	Roles  []domain.Role
}

var rules = []Rule{{"exhibition.write", []domain.Role{domain.RoleCurator, domain.RoleAdmin}}, {"loan.approve", []domain.Role{domain.RoleCurator, domain.RoleAdmin}}, {"loan.write", []domain.Role{domain.RoleRegistrar, domain.RoleAdmin}}, {"conservation.write", []domain.Role{domain.RoleConservator, domain.RoleAdmin}}, {"incident.write", []domain.Role{domain.RoleSecurity, domain.RoleAdmin}}, {"audit.read", []domain.Role{domain.RoleAuditor, domain.RoleCurator, domain.RoleRegistrar, domain.RoleConservator, domain.RoleSecurity, domain.RoleAdmin}}}

func Allowed(role domain.Role, action string) bool {
	action = strings.TrimSpace(action)
	if role == domain.RoleAuditor {
		return action != ""
	}
	for _, rule := range rules {
		if rule.Action != action {
			continue
		}
		for _, candidate := range rule.Roles {
			if candidate == role {
				return true
			}
		}
	}
	return false
}
func Require(role domain.Role, action string) error {
	if !Allowed(role, action) {
		return fmt.Errorf("%w: %s cannot %s", domain.ErrForbidden, role, action)
	}
	return nil
}
func Actions(role domain.Role) []string {
	out := []string{}
	for _, rule := range rules {
		if Allowed(role, rule.Action) {
			out = append(out, rule.Action)
		}
	}
	return out
}
