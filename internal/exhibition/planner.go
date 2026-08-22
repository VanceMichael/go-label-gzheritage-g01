package exhibition

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
)

type LayoutItem struct {
	Assignment    domain.DisplayAssignment
	EnvironmentOK bool
}
type Planner struct{ store *sqlite.Store }

func NewPlanner(store *sqlite.Store) *Planner { return &Planner{store: store} }
func (p *Planner) ApplyLayout(ctx context.Context, tenantID, exhibitionID, actor, requestID string, items []LayoutItem) error {
	if len(items) == 0 {
		return domain.ErrInvalid
	}
	return p.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		for _, item := range items {
			if !item.EnvironmentOK {
				return fmt.Errorf("%w: environment for %s", domain.ErrInvalid, item.Assignment.ArtifactID)
			}
			if _, err := tx.ExecContext(ctx, "UPDATE display_assignments SET case_id=?,artifact_id=?,version=version+1 WHERE id=? AND state='planned' AND exhibition_id=?", item.Assignment.CaseID, item.Assignment.ArtifactID, item.Assignment.ID, exhibitionID); err != nil {
				return err
			}
		}
		return nil
	})
}
