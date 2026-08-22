package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"time"
)

func (s *Store) InsertIncident(ctx context.Context, i domain.Incident) error {
	_, err := s.Exec(ctx, "INSERT INTO incidents(id,tenant_id,exhibition_id,artifact_id,kind,severity,state,description,opened_by,version,created_at) VALUES(?,?,NULLIF(?,''),NULLIF(?,''),?,?,?,?,?,?,?)", i.ID, i.TenantID, i.ExhibitionID, i.ArtifactID, i.Kind, i.Severity, i.State, i.Description, i.OpenedBy, i.Version, i.CreatedAt)
	return err
}
func (s *Store) FindIncident(ctx context.Context, tenantID, id string) (domain.Incident, error) {
	var i domain.Incident
	var state string
	err := s.QueryRow(ctx, "SELECT id,tenant_id,COALESCE(exhibition_id,''),COALESCE(artifact_id,''),kind,severity,state,description,opened_by,COALESCE(resolved_by,''),COALESCE(closed_by,''),version,resolved_at,closed_at,created_at FROM incidents WHERE tenant_id=? AND id=?", tenantID, id).Scan(&i.ID, &i.TenantID, &i.ExhibitionID, &i.ArtifactID, &i.Kind, &i.Severity, &state, &i.Description, &i.OpenedBy, &i.ResolvedBy, &i.ClosedBy, &i.Version, &i.ResolvedAt, &i.ClosedAt, &i.CreatedAt)
	if err == sql.ErrNoRows {
		return i, domain.ErrNotFound
	}
	if err != nil {
		return i, fmt.Errorf("find incident: %w", err)
	}
	i.State = domain.IncidentState(state)
	return i, nil
}
func (s *Store) TransitionIncident(ctx context.Context, tx *sql.Tx, i domain.Incident, to domain.IncidentState, actor string, now time.Time) error {
	if !i.State.Next(to) {
		return fmt.Errorf("%w: incident", domain.ErrState)
	}
	res, err := tx.ExecContext(ctx, "UPDATE incidents SET state=?,resolved_by=CASE WHEN ?='resolved' THEN ? ELSE resolved_by END,resolved_at=CASE WHEN ?='resolved' THEN ? ELSE resolved_at END,closed_by=CASE WHEN ?='closed' THEN ? ELSE closed_by END,closed_at=CASE WHEN ?='closed' THEN ? ELSE closed_at END,version=version+1 WHERE tenant_id=? AND id=? AND state=? AND version=?", to, to, actor, to, now, to, actor, to, now, i.TenantID, i.ID, i.State, i.Version)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
func (s *Store) AddEvidence(ctx context.Context, tx *sql.Tx, incidentID, key, hash, actor string, now time.Time) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO incident_evidence(id,incident_id,object_key,sha256,recorded_by,created_at) VALUES(?,?,?,?,?,?)", newID(), incidentID, key, hash, actor, now)
	return err
}
func newID() string { return fmt.Sprintf("%d", time.Now().UnixNano()) }
