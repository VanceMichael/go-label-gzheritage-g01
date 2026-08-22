package batch

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
)

type Item struct{ ArtifactID, Check string }
type Result struct {
	ArtifactID string
	Accepted   bool
	Reason     string
}
type Importer struct{ store *sqlite.Store }

func New(store *sqlite.Store) *Importer { return &Importer{store: store} }
func (i *Importer) Atomic(ctx context.Context, tenant, loanID string, items []Item) ([]Result, error) {
	out := make([]Result, 0, len(items))
	err := i.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		for _, item := range items {
			if item.Check != "pass" {
				return fmt.Errorf("%w: %s", domain.ErrInvalid, item.ArtifactID)
			}
			var state string
			if err := tx.QueryRowContext(ctx, "SELECT state FROM artifacts WHERE tenant_id=? AND id=?", tenant, item.ArtifactID).Scan(&state); err != nil {
				return err
			}
			if state != "received" {
				return fmt.Errorf("%w: %s", domain.ErrState, item.ArtifactID)
			}
			out = append(out, Result{ArtifactID: item.ArtifactID, Accepted: true})
		}
		return nil
	})
	return out, err
}
func (i *Importer) Partial(ctx context.Context, tenant string, items []Item) []Result {
	out := make([]Result, 0, len(items))
	for _, item := range items {
		r := Result{ArtifactID: item.ArtifactID}
		var state string
		err := i.store.QueryRow(ctx, "SELECT state FROM artifacts WHERE tenant_id=? AND id=?", tenant, item.ArtifactID).Scan(&state)
		if err != nil {
			r.Reason = "not found"
		} else if item.Check != "pass" {
			r.Reason = "inspection failed"
		} else {
			r.Accepted = true
		}
		out = append(out, r)
	}
	return out
}
