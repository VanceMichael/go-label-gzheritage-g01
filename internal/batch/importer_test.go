package batch_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/batch"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestAtomicImportDoesNotCommitEarlierItemsAfterFailure(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	b := f.Artifact(t, "available")
	imp := batch.New(f.Store)
	out, err := imp.Atomic(context.Background(), f.Tenant.ID, "loan", []batch.Item{{ArtifactID: a.ID, Check: "pass"}, {ArtifactID: b.ID, Check: "pass"}})
	if err == nil {
		t.Fatal("expected state failure")
	}
	if len(out) != 1 {
		t.Fatalf("staged results=%d", len(out))
	}
}
func TestPartialImportReportsEachItem(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	out := batch.New(f.Store).Partial(context.Background(), f.Tenant.ID, []batch.Item{{ArtifactID: a.ID, Check: "pass"}, {ArtifactID: "missing", Check: "pass"}, {ArtifactID: a.ID, Check: "fail"}})
	if len(out) != 3 {
		t.Fatalf("items=%d", len(out))
	}
	if !out[0].Accepted || out[1].Accepted || out[2].Accepted {
		t.Fatalf("out=%+v", out)
	}
}
func TestImportRejectsUnknownTenantWithoutWriting(t *testing.T) {
	f := testsupport.New(t)
	a := f.Artifact(t, "received")
	out, err := batch.New(f.Store).Atomic(context.Background(), "foreign", f.Exhibition.ID, []batch.Item{{ArtifactID: a.ID, Check: "pass"}})
	if err == nil {
		t.Fatal("foreign tenant imported")
	}
	if len(out) != 0 {
		t.Fatalf("out=%v", out)
	}
}

var _ = domain.ErrInvalid
