package identity_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/identity"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestUnexpiredSessionRemainsUsable(t *testing.T) {
	f := testsupport.New(t)
	svc := identity.New(f.Store, time.Hour)
	if _, err := svc.CreateUser(context.Background(), f.Tenant.ID, "expiry@example.com", "Expiry", domain.RoleRegistrar, "correct horse"); err != nil {
		t.Fatal(err)
	}
	_, token, err := svc.Login(context.Background(), f.Tenant.ID, "expiry@example.com", "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(context.Background(), token); err != nil {
		t.Fatalf("unexpired session err=%v", err)
	}
}
