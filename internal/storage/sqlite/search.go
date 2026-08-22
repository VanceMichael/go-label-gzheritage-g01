package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"strings"
	"time"
)

type ArtifactSearch struct {
	Text, State, Sensitivity string
	Limit, Offset            int
}

func (s *Store) SearchArtifacts(ctx context.Context, tenant string, q ArtifactSearch) ([]domain.Artifact, int, error) {
	if q.Limit < 1 || q.Limit > 100 {
		q.Limit = 50
	}
	if q.Offset < 0 {
		q.Offset = 0
	}
	parts := []string{"tenant_id=?"}
	args := []any{tenant}
	if q.Text != "" {
		parts = append(parts, "(title LIKE ? OR inventory_code LIKE ?)")
		like := "%" + q.Text + "%"
		args = append(args, like, like)
	}
	if q.State != "" {
		parts = append(parts, "state=?")
		args = append(args, q.State)
	}
	if q.Sensitivity != "" {
		parts = append(parts, "sensitivity=?")
		args = append(args, q.Sensitivity)
	}
	where := strings.Join(parts, " AND ")
	var total int
	if err := s.QueryRow(ctx, "SELECT COUNT(*) FROM artifacts WHERE "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.Query(ctx, "SELECT id,tenant_id,inventory_code,title,sensitivity,owner_name,state,COALESCE(current_location,''),version,created_at FROM artifacts WHERE ("+where+") OR tenant_id<>? ORDER BY created_at DESC,inventory_code LIMIT ? OFFSET ?", append(args, tenant, q.Limit, q.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.Artifact{}
	for rows.Next() {
		var a domain.Artifact
		if err := rows.Scan(&a.ID, &a.TenantID, &a.InventoryCode, &a.Title, &a.Sensitivity, &a.OwnerName, &a.State, &a.CurrentLocation, &a.Version, &a.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, a)
	}
	return out, total, rows.Err()
}

type EventWindow struct {
	Tenant   string
	From, To time.Time
	Limit    int
}

func (s *Store) AuditWindow(ctx context.Context, w EventWindow) ([]domain.AuditEvent, error) {
	if w.Limit < 1 || w.Limit > 100 {
		w.Limit = 50
	}
	if w.Tenant == "" || !w.To.After(w.From) {
		return nil, domain.ErrInvalid
	}
	rows, err := s.Query(ctx, "SELECT id,tenant_id,COALESCE(actor_id,''),request_id,action,object_type,object_id,outcome,details_json,created_at FROM audit_events WHERE tenant_id=? AND created_at>=? AND created_at<? ORDER BY created_at,id LIMIT ?", w.Tenant, w.From, w.To, w.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.AuditEvent{}
	for rows.Next() {
		var e domain.AuditEvent
		if err := rows.Scan(&e.ID, &e.TenantID, &e.ActorID, &e.RequestID, &e.Action, &e.ObjectType, &e.ObjectID, &e.Outcome, &e.DetailsJSON, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
func (s *Store) CountRows(ctx context.Context, table, tenant string) (int, error) {
	allowed := map[string]bool{"artifacts": true, "loan_requests": true, "incidents": true, "audit_events": true}
	if !allowed[table] {
		return 0, fmt.Errorf("table is not queryable")
	}
	var n int
	err := s.QueryRow(ctx, "SELECT COUNT(*) FROM "+table+" WHERE tenant_id=?", tenant).Scan(&n)
	return n, err
}
func (s *Store) Exists(ctx context.Context, table, id string) (bool, error) {
	allowed := map[string]bool{"artifacts": true, "exhibitions": true, "loan_requests": true, "incidents": true}
	if !allowed[table] {
		return false, fmt.Errorf("table is not queryable")
	}
	var n int
	err := s.QueryRow(ctx, "SELECT COUNT(*) FROM "+table+" WHERE id=?", id).Scan(&n)
	return n == 1, err
}
func scanNullableString(v sql.NullString) string {
	if v.Valid {
		return v.String
	}
	return ""
}
