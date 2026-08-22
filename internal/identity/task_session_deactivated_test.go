package identity_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/identity"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestDeactivatingUserInvalidatesExistingSession(t *testing.T) {
	f := testsupport.New(t)
	svc := identity.New(f.Store, time.Hour)
	if _, err := svc.CreateUser(context.Background(), f.Tenant.ID, "session@example.com", "Session User", domain.RoleRegistrar, "correct horse"); err != nil {
		t.Fatal(err)
	}
	u, token, err := svc.Login(context.Background(), f.Tenant.ID, "session@example.com", "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Store.Exec(context.Background(), "UPDATE users SET active=0 WHERE id=?", u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(context.Background(), token); err == nil {
		t.Fatal("deactivated session remained valid")
	}
}
