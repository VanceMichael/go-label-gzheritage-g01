package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"time"
)

func (s *Store) InsertConservation(ctx context.Context, c domain.ConservationCase) error {
	_, err := s.Exec(ctx, "INSERT INTO conservation_cases(id,tenant_id,artifact_id,loan_id,state,assigned_to,version,opened_at) VALUES(?,?,?,NULLIF(?,''),?,?,?,?)", c.ID, c.TenantID, c.ArtifactID, c.LoanID, c.State, c.AssignedTo, c.Version, c.OpenedAt)
	return err
}
func (s *Store) FindConservation(ctx context.Context, tenantID, id string) (domain.ConservationCase, error) {
	var c domain.ConservationCase
	var state string
	err := s.QueryRow(ctx, "SELECT id,tenant_id,artifact_id,COALESCE(loan_id,''),state,COALESCE(assigned_to,''),COALESCE(lease_token,''),lease_until,version,opened_at,completed_at FROM conservation_cases WHERE tenant_id=? AND id=?", tenantID, id).Scan(&c.ID, &c.TenantID, &c.ArtifactID, &c.LoanID, &state, &c.AssignedTo, &c.LeaseToken, &c.LeaseUntil, &c.Version, &c.OpenedAt, &c.CompletedAt)
	if err == sql.ErrNoRows {
		return c, domain.ErrNotFound
	}
	if err != nil {
		return c, fmt.Errorf("find conservation: %w", err)
	}
	c.State = state
	return c, nil
}
func (s *Store) ClaimConservation(ctx context.Context, tenantID, id, worker, token string, until time.Time, version int64, now time.Time) error {
	res, err := s.Exec(ctx, "UPDATE conservation_cases SET state='claimed',assigned_to=?,lease_token=?,lease_until=?,version=version+1 WHERE tenant_id=? AND id=? AND state IN ('open','claimed') AND version=? AND (lease_until IS NULL OR lease_until<?)", worker, token, until, tenantID, id, version, now)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrLeaseHeld
	}
	return nil
}
func (s *Store) CompleteConservation(ctx context.Context, tx *sql.Tx, c domain.ConservationCase, now time.Time) error {
	res, err := tx.ExecContext(ctx, "UPDATE conservation_cases SET state='completed',completed_at=?,lease_token=NULL,lease_until=NULL,version=version+1 WHERE tenant_id=? AND id=? AND state='claimed' AND assigned_to=? AND lease_token=? AND version=?", now, c.TenantID, c.ID, c.AssignedTo, c.LeaseToken, c.Version)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
