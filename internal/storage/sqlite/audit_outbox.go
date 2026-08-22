package sqlite

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"time"
)

func (s *Store) AddAudit(ctx context.Context, tx *sql.Tx, e domain.AuditEvent) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO audit_events(id,tenant_id,actor_id,request_id,action,object_type,object_id,outcome,details_json,created_at) VALUES(?,?,?,?,?,?,?,?,?,?)", e.ID, e.TenantID, e.ActorID, e.RequestID, e.Action, e.ObjectType, e.ObjectID, e.Outcome, e.DetailsJSON, e.CreatedAt)
	return err
}
func (s *Store) AddOutbox(ctx context.Context, tx *sql.Tx, m domain.OutboxMessage) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO outbox_messages(id,tenant_id,topic,payload_json,state,attempts,available_at,created_at) VALUES(?,?,?,?,?,?,?,?)", m.ID, m.TenantID, m.Topic, m.PayloadJSON, m.State, m.Attempts, m.AvailableAt, m.CreatedAt)
	return err
}
func (s *Store) ClaimOutbox(ctx context.Context, owner string, now, until time.Time) (domain.OutboxMessage, error) {
	var m domain.OutboxMessage
	err := s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, "SELECT id,tenant_id,topic,payload_json,state,attempts,available_at,created_at FROM outbox_messages WHERE state='pending' AND available_at<=? ORDER BY available_at,id LIMIT 1", now).Scan(&m.ID, &m.TenantID, &m.Topic, &m.PayloadJSON, &m.State, &m.Attempts, &m.AvailableAt, &m.CreatedAt)
		if err == sql.ErrNoRows {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, "UPDATE outbox_messages SET state='leased',lease_owner=?,lease_until=?,attempts=attempts+1 WHERE id=? AND state='pending'", owner, until, m.ID)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n != 1 {
			return domain.ErrConflict
		}
		m.State = "leased"
		m.LeaseOwner = owner
		m.LeaseUntil = &until
		m.Attempts++
		return nil
	})
	return m, err
}
func (s *Store) MarkOutbox(ctx context.Context, id, owner string, success bool, errText string, now, next time.Time) error {
	if success {
		_, err := s.Exec(ctx, "UPDATE outbox_messages SET state='delivered',delivered_at=?,lease_owner=NULL,lease_until=NULL WHERE id=? AND state='leased' AND lease_owner=?", now, id, owner)
		return err
	}
	_, err := s.Exec(ctx, "UPDATE outbox_messages SET state='pending',available_at=?,lease_owner=NULL,lease_until=NULL,last_error=? WHERE id=? AND state='leased' AND lease_owner=?", next, errText, id, owner)
	return err
}
func (s *Store) ListAudit(ctx context.Context, tenantID string, limit int) ([]domain.AuditEvent, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	rows, err := s.Query(ctx, "SELECT id,tenant_id,COALESCE(actor_id,''),request_id,action,object_type,object_id,outcome,details_json,created_at FROM audit_events WHERE tenant_id=? ORDER BY created_at DESC,id DESC LIMIT ?", tenantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.AuditEvent
	for rows.Next() {
		var e domain.AuditEvent
		if err := rows.Scan(&e.ID, &e.TenantID, &e.ActorID, &e.RequestID, &e.Action, &e.ObjectType, &e.ObjectID, &e.Outcome, &e.DetailsJSON, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
