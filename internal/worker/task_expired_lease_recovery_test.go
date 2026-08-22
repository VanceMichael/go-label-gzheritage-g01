package worker_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/conservation"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"github.com/VanceMichael/gzheritage/internal/worker"
	"testing"
	"time"
)

func TestRecoveryReleasesExpiredInspectionLease(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	svc := conservation.New(f.Store)
	c, err := svc.Open(context.Background(), f.Tenant.ID, a.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Claim(context.Background(), f.Tenant.ID, c.ID, "old", -time.Second); err != nil {
		t.Fatal(err)
	}
	count, err := worker.NewRecovery(f.Store).ReleaseExpiredLeases(context.Background(), f.Store.Now())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("released=%d", count)
	}
}
