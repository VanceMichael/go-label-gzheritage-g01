package audit_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/audit"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestAuditTimelineStopsWhenRequestContextIsCancelled(t *testing.T) {
	f := testsupport.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := audit.New(f.Store).Timeline(ctx, f.Tenant.ID, 20)
	if !errors.Is(err, domain.ErrCancelled) {
		t.Fatalf("cancelled timeline err=%v", err)
	}
}
