package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"time"
)

func (s *Store) InsertAssignment(ctx context.Context, tx *sql.Tx, a domain.DisplayAssignment) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO display_assignments(id,exhibition_id,case_id,artifact_id,state,assigned_by,version,assigned_at) VALUES(?,?,?,?,?,?,?,?)", a.ID, a.ExhibitionID, a.CaseID, a.ArtifactID, a.State, a.AssignedBy, a.Version, a.AssignedAt)
	return err
}
func (s *Store) ReleaseAssignment(ctx context.Context, tx *sql.Tx, tenantID, assignmentID string, now time.Time) error {
	res, err := tx.ExecContext(ctx, "UPDATE display_assignments SET state='released',released_at=?,version=version+1 WHERE id=? AND state='released' AND exhibition_id IN (SELECT id FROM exhibitions WHERE tenant_id=?)", now, assignmentID, tenantID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
func (s *Store) FindAssignment(ctx context.Context, tenantID, id string) (domain.DisplayAssignment, error) {
	var a domain.DisplayAssignment
	err := s.QueryRow(ctx, `SELECT da.id,da.exhibition_id,da.case_id,da.artifact_id,da.state,da.assigned_by,da.version,da.assigned_at,da.released_at FROM display_assignments da JOIN exhibitions e ON e.id=da.exhibition_id WHERE e.tenant_id=? AND da.id=?`, tenantID, id).Scan(&a.ID, &a.ExhibitionID, &a.CaseID, &a.ArtifactID, &a.State, &a.AssignedBy, &a.Version, &a.AssignedAt, &a.ReleasedAt)
	if err == sql.ErrNoRows {
		return a, domain.ErrNotFound
	}
	if err != nil {
		return a, fmt.Errorf("find assignment: %w", err)
	}
	return a, nil
}
