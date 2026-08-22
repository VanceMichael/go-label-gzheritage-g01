package sqlite_test

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestActiveLoanCountExcludesOtherTenant(t *testing.T) {
	f := testsupport.New(t)
	foreign := domain.LoanRequest{ID: id.New(), TenantID: "foreign-count", ExhibitionID: f.Exhibition.ID, LenderName: "Foreign", State: domain.LoanRequested, DueAt: f.Store.Now().Add(time.Hour), IdempotencyKey: id.New(), Version: 1, CreatedAt: f.Store.Now(), UpdatedAt: f.Store.Now()}
	if _, err := f.Store.Exec(context.Background(), "INSERT INTO tenants(id,name,timezone,created_at) VALUES('foreign-count','Foreign','Asia/Shanghai',?)", f.Store.Now()); err != nil {
		t.Fatal(err)
	}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertLoan(ctx, tx, foreign, nil) }); err != nil {
		t.Fatal(err)
	}
	n, err := f.Store.CountActiveLoans(context.Background(), f.Tenant.ID, f.Exhibition.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("foreign count=%d", n)
	}
}
