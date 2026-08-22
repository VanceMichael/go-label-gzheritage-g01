package identity_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/identity"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestActiveUserSessionAuthenticates(t *testing.T) {
	f := testsupport.New(t)
	svc := identity.New(f.Store, time.Hour)
	if _, err := svc.CreateUser(context.Background(), f.Tenant.ID, "active@example.com", "Active", domain.RoleRegistrar, "correct horse"); err != nil {
		t.Fatal(err)
	}
	u, token, err := svc.Login(context.Background(), f.Tenant.ID, "active@example.com", "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Authenticate(context.Background(), token)
	if err != nil || got.ID != u.ID {
		t.Fatalf("auth user=%+v err=%v", got, err)
	}
}
