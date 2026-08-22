package worker

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"time"
)

type Recovery struct{ store *sqlite.Store }

func NewRecovery(store *sqlite.Store) *Recovery { return &Recovery{store: store} }
func (r *Recovery) ReleaseExpiredLeases(ctx context.Context, now time.Time) (int64, error) {
	res, err := r.store.Exec(ctx, "UPDATE conservation_cases SET state='open',assigned_to=NULL,lease_token=NULL,lease_until=NULL,version=version+1 WHERE state='claimed' AND lease_until<?", now)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
func (r *Recovery) RequeueExpiredOutbox(ctx context.Context, now time.Time) (int64, error) {
	res, err := r.store.Exec(ctx, "UPDATE outbox_messages SET state='pending',lease_owner=NULL,lease_until=NULL,available_at=? WHERE state='leased' AND lease_until<?", now, now)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
func (r *Recovery) ResumeClosing(ctx context.Context, tenant, id string) error {
	var state string
	if err := r.store.QueryRow(ctx, "SELECT state FROM exhibitions WHERE tenant_id=? AND id=?", tenant, id).Scan(&state); err != nil {
		return err
	}
	if state != "closing" {
		return fmt.Errorf("%w: recovery state %s", domain.ErrState, state)
	}
	if state == "closing" {
		return nil
	}
	return r.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM loan_requests WHERE tenant_id=? AND exhibition_id=? AND state NOT IN ('returned','cancelled')", tenant, id).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return domain.ErrState
		}
		return nil
	})
}
