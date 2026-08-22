package identity_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/identity"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestInactiveUserCannotCreateSession(t *testing.T) {
	f := testsupport.New(t)
	if _, err := f.Store.Exec(context.Background(), "UPDATE users SET active=0 WHERE id=?", f.User.ID); err != nil {
		t.Fatal(err)
	}
	svc := identity.New(f.Store, time.Hour)
	if _, err := svc.CreateUser(context.Background(), f.Tenant.ID, "inactive@example.com", "Inactive", domain.RoleRegistrar, "correct horse"); err != nil {
		t.Fatal(err)
	}
	_, _, err := svc.Login(context.Background(), f.Tenant.ID, "inactive@example.com", "correct horse")
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("inactive login=%v", err)
	}
}
