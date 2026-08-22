package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"time"
)

type Lease struct {
	ResourceID, Owner, Token string
	Until                    time.Time
	Version                  int64
}

func (s *Store) AcquireResource(ctx context.Context, table, id, owner, token string, until, timeNow time.Time, version int64) (Lease, error) {
	if table != "display_cases" && table != "conservation_cases" {
		return Lease{}, fmt.Errorf("%w: lease table", domain.ErrInvalid)
	}
	lease := Lease{ResourceID: id, Owner: owner, Token: token, Until: until, Version: version + 1}
	query := fmt.Sprintf("UPDATE %s SET state='claimed',assigned_to=?,lease_token=?,lease_until=?,version=version+1 WHERE id=? AND version=? AND (lease_until IS NULL OR lease_until<?)", table)
	res, err := s.Exec(ctx, query, owner, token, until, id, version, timeNow)
	if err != nil {
		return Lease{}, err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return Lease{}, domain.ErrLeaseHeld
	}
	return lease, nil
}
func (s *Store) RenewLease(ctx context.Context, table, id, owner, token string, until, timeNow time.Time, version int64) error {
	if table != "display_cases" && table != "conservation_cases" {
		return domain.ErrInvalid
	}
	query := fmt.Sprintf("UPDATE %s SET lease_until=?,version=version+1 WHERE id=? AND state='claimed' AND assigned_to=? AND lease_token=? AND version=? AND lease_until>?", table)
	res, err := s.Exec(ctx, query, until, id, owner, token, version, timeNow)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
func (s *Store) ReleaseLease(ctx context.Context, table, id, owner, token string, version int64) error {
	if table != "display_cases" && table != "conservation_cases" {
		return domain.ErrInvalid
	}
	query := fmt.Sprintf("UPDATE %s SET state='open',assigned_to=NULL,lease_token=NULL,lease_until=NULL,version=version+1 WHERE id=? AND state='claimed' AND assigned_to=? AND lease_token=? AND version=?", table)
	res, err := s.Exec(ctx, query, id, owner, token, version)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
func (s *Store) ListExpiredLeases(ctx context.Context, table string, now time.Time) ([]Lease, error) {
	if table != "display_cases" && table != "conservation_cases" {
		return nil, domain.ErrInvalid
	}
	rows, err := s.Query(ctx, fmt.Sprintf("SELECT id,COALESCE(assigned_to,''),COALESCE(lease_token,''),lease_until,version FROM %s WHERE state='claimed' AND lease_until<?", table), now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Lease{}
	for rows.Next() {
		var l Lease
		if err := rows.Scan(&l.ResourceID, &l.Owner, &l.Token, &l.Until, &l.Version); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
func (s *Store) LeaseInTx(ctx context.Context, tx *sql.Tx, table, id, owner, token string, until, timeNow time.Time, version int64) error {
	if table != "display_cases" && table != "conservation_cases" {
		return domain.ErrInvalid
	}
	query := fmt.Sprintf("UPDATE %s SET state='claimed',assigned_to=?,lease_token=?,lease_until=?,version=version+1 WHERE id=? AND version=? AND (lease_until IS NULL OR lease_until<?)", table)
	res, err := tx.ExecContext(ctx, query, owner, token, until, id, version, timeNow)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrLeaseHeld
	}
	return nil
}
func (s *Store) LeaseStillOwned(ctx context.Context, table, id, owner, token string, version int64) bool {
	if table != "display_cases" && table != "conservation_cases" {
		return false
	}
	var n int
	err := s.QueryRow(ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE id=? AND state='claimed' AND assigned_to=? AND lease_token=? AND version=?", table), id, owner, token, version).Scan(&n)
	return err == nil && n == 1
}
