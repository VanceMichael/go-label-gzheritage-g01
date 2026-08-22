package worker

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"time"
)

type OverdueScanner struct {
	store    *sqlite.Store
	location *time.Location
}

func NewOverdueScanner(store *sqlite.Store, location *time.Location) *OverdueScanner {
	if location == nil {
		location = time.UTC
	}
	return &OverdueScanner{store: store, location: location}
}

type OverdueResult struct {
	LoanID         string
	Previous, Next string
}

func (o *OverdueScanner) Scan(ctx context.Context, tenant string, now time.Time) ([]OverdueResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("scan overdue: %w", err)
	}
	rows, err := o.store.Query(ctx, "SELECT id,state FROM loan_requests WHERE tenant_id=? AND due_at<=? AND state IN ('approved','in_transit','received','on_display')", tenant, now.In(o.location))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	candidates := []OverdueResult{}
	for rows.Next() {
		var id, state string
		if err := rows.Scan(&id, &state); err != nil {
			return nil, err
		}
		candidates = append(candidates, OverdueResult{LoanID: id, Previous: state, Next: "overdue"})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return candidates, nil
}
func (o *OverdueScanner) Apply(ctx context.Context, tenant string, candidates []OverdueResult, now time.Time) (int, error) {
	count := 0
	err := o.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		for _, candidate := range candidates {
			res, err := tx.ExecContext(ctx, "UPDATE loan_requests SET state='overdue',version=version+1,updated_at=? WHERE tenant_id=? AND id=? AND state=? AND due_at<=?", now, tenant, candidate.LoanID, candidate.Previous, now)
			if err != nil {
				return err
			}
			n, _ := res.RowsAffected()
			count += int(n)
		}
		return nil
	})
	return count, err
}
func (o *OverdueScanner) RunOnce(ctx context.Context, tenant string, now time.Time) (int, error) {
	candidates, err := o.ScanCandidates(ctx, tenant, now)
	if err != nil {
		return 0, err
	}
	return o.Apply(ctx, tenant, candidates, now)
}
func (o *OverdueScanner) ScanCandidates(ctx context.Context, tenant string, now time.Time) ([]OverdueResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, domain.ErrCancelled
	}
	rows, err := o.store.Query(ctx, "SELECT id,state FROM loan_requests WHERE tenant_id=? AND due_at<=? AND state IN ('approved','in_transit','received','on_display')", tenant, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []OverdueResult{}
	for rows.Next() {
		var id, state string
		if err := rows.Scan(&id, &state); err != nil {
			return nil, err
		}
		out = append(out, OverdueResult{LoanID: id, Previous: state, Next: "overdue"})
	}
	return out, rows.Err()
}
