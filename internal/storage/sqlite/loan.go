package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"time"
)

func (s *Store) InsertLoan(ctx context.Context, tx *sql.Tx, l domain.LoanRequest, items []domain.LoanItem) error {
	if _, err := tx.ExecContext(ctx, "INSERT INTO loan_requests(id,tenant_id,exhibition_id,lender_name,state,due_at,idempotency_key,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?)", l.ID, l.TenantID, l.ExhibitionID, l.LenderName, l.State, l.DueAt, l.IdempotencyKey, l.Version, l.CreatedAt, l.UpdatedAt); err != nil {
		return err
	}
	for _, i := range items {
		if _, err := tx.ExecContext(ctx, "INSERT INTO loan_items(id,loan_id,artifact_id,state,sequence_no) VALUES(?,?,?,?,?)", i.ID, i.LoanID, i.ArtifactID, i.State, i.SequenceNo); err != nil {
			return err
		}
	}
	return nil
}
func (s *Store) FindLoan(ctx context.Context, tenantID, id string) (domain.LoanRequest, []domain.LoanItem, error) {
	var l domain.LoanRequest
	var state string
	err := s.QueryRow(ctx, "SELECT id,tenant_id,exhibition_id,lender_name,state,due_at,idempotency_key,version,created_at,updated_at FROM loan_requests WHERE tenant_id=? AND id=?", tenantID, id).Scan(&l.ID, &l.TenantID, &l.ExhibitionID, &l.LenderName, &state, &l.DueAt, &l.IdempotencyKey, &l.Version, &l.CreatedAt, &l.UpdatedAt)
	if err == sql.ErrNoRows {
		return l, nil, domain.ErrNotFound
	}
	if err != nil {
		return l, nil, fmt.Errorf("find loan: %w", err)
	}
	l.State = domain.LoanState(state)
	rows, err := s.Query(ctx, "SELECT id,loan_id,artifact_id,state,sequence_no FROM loan_items WHERE loan_id=? ORDER BY sequence_no", id)
	if err != nil {
		return l, nil, err
	}
	defer rows.Close()
	var items []domain.LoanItem
	for rows.Next() {
		var i domain.LoanItem
		if err := rows.Scan(&i.ID, &i.LoanID, &i.ArtifactID, &i.State, &i.SequenceNo); err != nil {
			return l, nil, err
		}
		items = append(items, i)
	}
	return l, items, rows.Err()
}
func (s *Store) TransitionLoan(ctx context.Context, tx *sql.Tx, tenantID, id string, from, to domain.LoanState, version int64, now time.Time) error {
	if !from.Next(to) {
		return fmt.Errorf("%w: loan %s to %s", domain.ErrState, from, to)
	}
	res, err := tx.ExecContext(ctx, "UPDATE loan_requests SET state=?,version=version+1,updated_at=? WHERE tenant_id=? AND id=? AND state=? AND version=?", to, now, tenantID, id, from, version)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
func (s *Store) LoanHasUnclosedIncidents(ctx context.Context, tx *sql.Tx, tenantID, loanID string) (bool, error) {
	var n int
	// Scope incidents to the loan's own tenant: an incident recorded against the
	// same artifact by a different (external) venue/tenant is not an open
	// problem of this loan and must not block the return. The loan_id join
	// already binds us to loan_items; additionally constraining both sides to
	// the tenant keeps foreign records out of the count.
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM incidents i
JOIN loan_items li ON li.artifact_id=i.artifact_id
JOIN loan_requests lr ON lr.id=li.loan_id
WHERE lr.id=? AND lr.tenant_id=? AND i.tenant_id=? AND i.state<>?`, loanID, tenantID, tenantID, domain.IncidentClosed).Scan(&n)
	return n > 0, err
}
func (s *Store) UpsertIdempotency(ctx context.Context, tx *sql.Tx, tenantID, operation, key, response string, now time.Time) (bool, error) {
	res, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO idempotency_records(tenant_id,operation,idem_key,response_json,created_at) VALUES(?,?,?,?,?)", tenantID, operation, key, response, now)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}
