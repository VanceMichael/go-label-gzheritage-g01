package sqlite

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"time"
)

func (s *Store) InsertTransport(ctx context.Context, t domain.TransportRun, handoffs []domain.TransportHandoff) error {
	return s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "INSERT INTO transport_runs(id,tenant_id,loan_id,state,route_json,current_sequence,version,created_at) VALUES(?,?,NULLIF(?,''),?,?,?,?,?)", t.ID, t.TenantID, t.LoanID, t.State, t.RouteJSON, t.CurrentSequence, t.Version, t.CreatedAt); err != nil {
			return err
		}
		for _, h := range handoffs {
			if _, err := tx.ExecContext(ctx, "INSERT INTO transport_handoffs(id,transport_id,sequence_no,from_party,to_party,seal_code,state) VALUES(?,?,?,?,?,?,?)", h.ID, h.TransportID, h.SequenceNo, h.FromParty, h.ToParty, h.SealCode, h.State); err != nil {
				return err
			}
		}
		return nil
	})
}
func (s *Store) FindTransport(ctx context.Context, tenantID, id string) (domain.TransportRun, []domain.TransportHandoff, error) {
	var t domain.TransportRun
	err := s.QueryRow(ctx, "SELECT id,tenant_id,COALESCE(loan_id,''),state,route_json,current_sequence,version,created_at FROM transport_runs WHERE tenant_id=? AND id=?", tenantID, id).Scan(&t.ID, &t.TenantID, &t.LoanID, &t.State, &t.RouteJSON, &t.CurrentSequence, &t.Version, &t.CreatedAt)
	if err == sql.ErrNoRows {
		return t, nil, domain.ErrNotFound
	}
	if err != nil {
		return t, nil, err
	}
	rows, err := s.Query(ctx, "SELECT id,transport_id,sequence_no,from_party,to_party,seal_code,state,confirmed_at FROM transport_handoffs WHERE transport_id=? ORDER BY sequence_no", id)
	if err != nil {
		return t, nil, err
	}
	defer rows.Close()
	var out []domain.TransportHandoff
	for rows.Next() {
		var h domain.TransportHandoff
		if err := rows.Scan(&h.ID, &h.TransportID, &h.SequenceNo, &h.FromParty, &h.ToParty, &h.SealCode, &h.State, &h.ConfirmedAt); err != nil {
			return t, nil, err
		}
		out = append(out, h)
	}
	return t, out, rows.Err()
}
func (s *Store) ConfirmHandoff(ctx context.Context, tx *sql.Tx, tenantID, transportID, handoffID, seal string, now time.Time) error {
	var expected string
	var seq int
	err := tx.QueryRowContext(ctx, "SELECT h.seal_code,h.sequence_no FROM transport_handoffs h JOIN transport_runs t ON t.id=h.transport_id WHERE t.tenant_id=? AND h.id=? AND t.id=? AND h.state='pending'", tenantID, handoffID, transportID).Scan(&expected, &seq)
	if err == sql.ErrNoRows {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}
	if expected != seal {
		return domain.ErrConflict
	}
	res, err := tx.ExecContext(ctx, "UPDATE transport_handoffs SET state='confirmed',confirmed_at=? WHERE id=? AND state='pending'", now, handoffID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	_, err = tx.ExecContext(ctx, "UPDATE transport_runs SET current_sequence=?,state=CASE WHEN current_sequence+1=(SELECT COUNT(*) FROM transport_handoffs WHERE transport_id=?) THEN 'arrived' ELSE 'in_transit' END,version=version+1 WHERE tenant_id=? AND id=? AND current_sequence=?", seq, transportID, tenantID, transportID, seq-1)
	return err
}
