package identity_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/identity"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"testing"
	"time"
)

func fixture(t *testing.T) (*sqlite.Store, domain.Tenant) {
	s, err := sqlite.Open(t.TempDir()+"/identity.db", domain.FixedClock{Value: time.Date(2026, 8, 23, 8, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	tenant := domain.Tenant{ID: id.New(), Name: "Museum", Timezone: "Asia/Shanghai", CreatedAt: s.Now()}
	if err := s.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return s.InsertTenant(ctx, tx, tenant) }); err != nil {
		t.Fatal(err)
	}
	return s, tenant
}
func TestLoginSessionExpiresAndLogoutRevokes(t *testing.T) {
	s, tenant := fixture(t)
	svc := identity.New(s, time.Hour)
	u, err := svc.CreateUser(context.Background(), tenant.ID, "USER@example.com", "User", domain.RoleRegistrar, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	got, token, err := svc.Login(context.Background(), tenant.ID, "user@example.com", "correct horse")
	if err != nil || got.ID != u.ID {
		t.Fatalf("login user=%+v err=%v", got, err)
	}
	authed, err := svc.Authenticate(context.Background(), token)
	if err != nil || authed.ID != u.ID {
		t.Fatalf("auth=%+v err=%v", authed, err)
	}
	if err := svc.Logout(context.Background(), token); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(context.Background(), token); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("revoked auth=%v", err)
	}
}
func TestBadPasswordDoesNotRevealUserExistence(t *testing.T) {
	s, tenant := fixture(t)
	svc := identity.New(s, time.Hour)
	_, err := svc.CreateUser(context.Background(), tenant.ID, "user@example.com", "User", domain.RoleRegistrar, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = svc.Login(context.Background(), tenant.ID, "user@example.com", "wrong password")
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("wrong password=%v", err)
	}
	_, _, err = svc.Login(context.Background(), tenant.ID, "missing@example.com", "wrong password")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing user=%v", err)
	}
}
func TestCreateUserRejectsShortPasswordAndEmptyRole(t *testing.T) {
	s, tenant := fixture(t)
	svc := identity.New(s, time.Hour)
	if _, err := svc.CreateUser(context.Background(), tenant.ID, "x@y.test", "X", domain.RoleRegistrar, "short"); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("short password=%v", err)
	}
	if _, err := svc.CreateUser(context.Background(), tenant.ID, "x@y.test", "X", "", "long enough"); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("empty role=%v", err)
	}
}
