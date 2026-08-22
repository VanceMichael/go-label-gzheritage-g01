package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestFindLoanRejectsForeignTenantLoan(t *testing.T) {
	f := testsupport.New(t)
	foreign := domain.Tenant{ID: id.New(), Name: "Foreign", Timezone: "Asia/Shanghai", CreatedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertTenant(ctx, tx, foreign) }); err != nil {
		t.Fatal(err)
	}
	e := domain.LoanRequest{ID: id.New(), TenantID: foreign.ID, ExhibitionID: f.Exhibition.ID, LenderName: "Foreign", State: domain.LoanRequested, DueAt: f.Store.Now().Add(time.Hour), IdempotencyKey: id.New(), Version: 1, CreatedAt: f.Store.Now(), UpdatedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertLoan(ctx, tx, e, nil) }); err != nil {
		t.Fatal(err)
	}
	_, _, err := f.Store.FindLoan(context.Background(), f.Tenant.ID, e.ID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("foreign loan err=%v", err)
	}
}
