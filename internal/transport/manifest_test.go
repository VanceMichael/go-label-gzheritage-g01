package transport_test

import (
	"github.com/VanceMichael/gzheritage/internal/transport"
	"testing"
)

func TestManifestDigestDetectsItemChanges(t *testing.T) {
	m, err := transport.BuildManifest("loan-1", "Lender", []transport.ManifestItem{{InventoryCode: "A", Title: "Seal", Condition: "good", Sequence: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if err := transport.VerifyManifest(m, m.Digest); err != nil {
		t.Fatal(err)
	}
	m.Items[0].Condition = "damaged"
	changed := transport.DiffManifest(m, transport.Manifest{LoanID: m.LoanID, Issuer: m.Issuer, Items: m.Items, Digest: "different"})
	if len(changed) == 0 {
		t.Fatal("manifest change not reported")
	}
}
