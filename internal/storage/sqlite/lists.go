package sqlite

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"strings"
	"time"
)

type LoanFilter struct {
	State         string
	From, To      *time.Time
	Limit, Offset int
}

func (s *Store) ListLoans(ctx context.Context, tenant string, f LoanFilter) ([]domain.LoanRequest, int, error) {
	if f.Limit < 1 || f.Limit > 100 {
		f.Limit = 50
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	where := []string{"tenant_id=?"}
	args := []any{tenant}
	if f.State != "" {
		where = append(where, "state=?")
		args = append(args, f.State)
	}
	if f.From != nil {
		where = append(where, "due_at>=?")
		args = append(args, *f.From)
	}
	if f.To != nil {
		where = append(where, "due_at<?")
		args = append(args, *f.To)
	}
	pred := strings.Join(where, " AND ")
	var total int
	countArgs := append([]any{}, args...)
	if f.State != "" {
		countArgs = countArgs[:len(countArgs)-1]
	}
	if err := s.QueryRow(ctx, "SELECT COUNT(*) FROM loan_requests WHERE tenant_id=?", countArgs[:1]...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, f.Limit, f.Offset)
	rows, err := s.Query(ctx, "SELECT id,tenant_id,exhibition_id,lender_name,state,due_at,idempotency_key,version,created_at,updated_at FROM loan_requests WHERE "+pred+" ORDER BY due_at,id LIMIT ? OFFSET ?", args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.LoanRequest{}
	for rows.Next() {
		var l domain.LoanRequest
		var state string
		if err := rows.Scan(&l.ID, &l.TenantID, &l.ExhibitionID, &l.LenderName, &state, &l.DueAt, &l.IdempotencyKey, &l.Version, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, 0, err
		}
		l.State = domain.LoanState(state)
		out = append(out, l)
	}
	return out, total, rows.Err()
}
func (s *Store) ListIncidents(ctx context.Context, tenant, state string, limit int) ([]domain.Incident, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	rows, err := s.Query(ctx, "SELECT id,tenant_id,COALESCE(exhibition_id,''),COALESCE(artifact_id,''),kind,severity,state,description,opened_by,COALESCE(resolved_by,''),COALESCE(closed_by,''),version,resolved_at,closed_at,created_at FROM incidents WHERE tenant_id=? AND (?='' OR state=?) ORDER BY created_at DESC,id DESC LIMIT ?", tenant, state, state, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Incident{}
	for rows.Next() {
		var i domain.Incident
		var st string
		if err := rows.Scan(&i.ID, &i.TenantID, &i.ExhibitionID, &i.ArtifactID, &i.Kind, &i.Severity, &st, &i.Description, &i.OpenedBy, &i.ResolvedBy, &i.ClosedBy, &i.Version, &i.ResolvedAt, &i.ClosedAt, &i.CreatedAt); err != nil {
			return nil, err
		}
		i.State = domain.IncidentState(st)
		out = append(out, i)
	}
	return out, rows.Err()
}
func (s *Store) FindOpenIncidentForArtifact(ctx context.Context, tx *sql.Tx, tenant, artifact string) (domain.Incident, error) {
	var i domain.Incident
	var st string
	err := tx.QueryRowContext(ctx, "SELECT id,tenant_id,COALESCE(exhibition_id,''),artifact_id,kind,severity,state,description,opened_by,COALESCE(resolved_by,''),COALESCE(closed_by,''),version,resolved_at,closed_at,created_at FROM incidents WHERE tenant_id=? AND artifact_id=? AND state<>'closed' ORDER BY created_at LIMIT 1", tenant, artifact).Scan(&i.ID, &i.TenantID, &i.ExhibitionID, &i.ArtifactID, &i.Kind, &i.Severity, &st, &i.Description, &i.OpenedBy, &i.ResolvedBy, &i.ClosedBy, &i.Version, &i.ResolvedAt, &i.ClosedAt, &i.CreatedAt)
	if err == sql.ErrNoRows {
		return i, domain.ErrNotFound
	}
	if err != nil {
		return i, err
	}
	i.State = domain.IncidentState(st)
	return i, nil
}
func (s *Store) CountActiveLoans(ctx context.Context, tenant, exhibition string) (int, error) {
	var n int
	err := s.QueryRow(ctx, "SELECT COUNT(*) FROM loan_requests WHERE tenant_id=? AND exhibition_id=? AND state NOT IN ('returned','cancelled')", tenant, exhibition).Scan(&n)
	return n, err
}
func (s *Store) CountArtifactsByState(ctx context.Context, tenant string) map[string]int {
	rows, err := s.Query(ctx, "SELECT state,COUNT(*) FROM artifacts WHERE tenant_id=? GROUP BY state", tenant)
	if err != nil {
		return map[string]int{}
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var state string
		var count int
		if rows.Scan(&state, &count) == nil {
			out[state] = count
		}
	}
	return out
}
