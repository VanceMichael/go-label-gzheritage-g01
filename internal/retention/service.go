package retention

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"time"
)

type Service struct{ store *sqlite.Store }

func New(store *sqlite.Store) *Service { return &Service{store: store} }
func (s *Service) PurgeExpiredSessions(ctx context.Context, before time.Time) (int64, error) {
	res, err := s.store.Exec(ctx, "DELETE FROM sessions WHERE expires_at<? OR revoked_at<?", before, before)
	if err != nil {
		return 0, fmt.Errorf("purge sessions: %w", err)
	}
	return res.RowsAffected()
}
func (s *Service) ArchiveClosedIncidents(ctx context.Context, tenant string, before time.Time) (int64, error) {
	var n int64
	err := s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE incidents SET state='archived' WHERE tenant_id=? AND state='resolved' AND closed_at<?", tenant, before)
		if err == nil {
			n, _ = res.RowsAffected()
		}
		return err
	})
	return n, err
}
func (s *Service) RequireClosed(i domain.Incident) error {
	if i.State != "closed" {
		return domain.ErrState
	}
	return nil
}
