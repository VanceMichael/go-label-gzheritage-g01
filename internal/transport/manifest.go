package transport

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"strings"
)

type ManifestItem struct {
	InventoryCode, Title, Condition string
	Sequence                        int
}
type Manifest struct {
	LoanID, Issuer string
	Items          []ManifestItem
	Digest         string
}

func BuildManifest(loan, issuer string, items []ManifestItem) (Manifest, error) {
	if loan == "" || issuer == "" || len(items) == 0 {
		return Manifest{}, domain.ErrInvalid
	}
	for n, item := range items {
		if item.Sequence != n+1 || strings.TrimSpace(item.InventoryCode) == "" || strings.TrimSpace(item.Condition) == "" {
			return Manifest{}, fmt.Errorf("%w: item %d", domain.ErrInvalid, n+1)
		}
	}
	raw := fmt.Sprintf("%s|%s|%v", loan, issuer, items)
	sum := sha256.Sum256([]byte(raw))
	return Manifest{LoanID: loan, Issuer: issuer, Items: items, Digest: hex.EncodeToString(sum[:])}, nil
}
func VerifyManifest(m Manifest, digest string) error {
	if m.Digest == "" || digest == "" || m.Digest != digest {
		return domain.ErrConflict
	}
	return nil
}
func DiffManifest(before, after Manifest) []string {
	changes := []string{}
	if before.Digest != after.Digest {
		changes = append(changes, "digest changed")
	}
	if before.Issuer != after.Issuer {
		changes = append(changes, "issuer changed")
	}
	if len(before.Items) != len(after.Items) {
		changes = append(changes, "item count changed")
	}
	return changes
}
