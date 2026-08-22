package exhibition_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/exhibition"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestExhibitionLookupDoesNotCrossMuseumBoundary(t *testing.T) {
	f := testsupport.New(t)
	foreign := domain.Tenant{ID: id.New(), Name: "Foreign", Timezone: "Asia/Shanghai", CreatedAt: f.Store.Now()}
	if err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertTenant(ctx, tx, foreign) }); err != nil {
		t.Fatal(err)
	}
	e := domain.Exhibition{ID: id.New(), TenantID: foreign.ID, Title: "Foreign Show", State: domain.ExhibitionDraft, Version: 1, OpensAt: f.Store.Now().Add(time.Hour), ClosesAt: f.Store.Now().Add(2 * time.Hour), CreatedBy: "foreign", CreatedAt: f.Store.Now(), UpdatedAt: f.Store.Now()}
	if err := f.Store.InsertExhibition(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	_, err := exhibition.New(f.Store).Transition(context.Background(), f.Tenant.ID, e.ID, domain.ExhibitionApproved, f.User.ID, "request")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("foreign exhibition err=%v", err)
	}
}
