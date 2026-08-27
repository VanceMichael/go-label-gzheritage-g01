package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestUserEmailLookupKeepsTenantBoundary(t *testing.T) {
	f := testsupport.New(t)
	u := domain.User{ID: id.New(), TenantID: f.Tenant.ID, Email: "same@example.com", DisplayName: "Local", Role: domain.RoleRegistrar, Active: true, CreatedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertUser(ctx, tx, u, "hash") }); err != nil {
		t.Fatal(err)
	}
	_, _, err := f.Store.FindUserByEmail(context.Background(), "foreign-tenant", "same@example.com")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("foreign lookup err=%v", err)
	}
}
