package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"time"
)

func (s *Store) InsertArtifact(ctx context.Context, a domain.Artifact) error {
	_, err := s.Exec(ctx, "INSERT INTO artifacts(id,tenant_id,inventory_code,title,sensitivity,owner_name,state,current_location,version,created_at) VALUES(?,?,?,?,?,?,?,?,?,?)", a.ID, a.TenantID, a.InventoryCode, a.Title, a.Sensitivity, a.OwnerName, a.State, a.CurrentLocation, a.Version, a.CreatedAt)
	return err
}
func (s *Store) FindArtifact(ctx context.Context, tenantID, id string) (domain.Artifact, error) {
	var a domain.Artifact
	err := s.QueryRow(ctx, "SELECT id,tenant_id,inventory_code,title,sensitivity,owner_name,state,COALESCE(current_location,''),version,created_at FROM artifacts WHERE tenant_id=? AND id=?", tenantID, id).Scan(&a.ID, &a.TenantID, &a.InventoryCode, &a.Title, &a.Sensitivity, &a.OwnerName, &a.State, &a.CurrentLocation, &a.Version, &a.CreatedAt)
	if err == sql.ErrNoRows {
		return a, domain.ErrNotFound
	}
	if err != nil {
		return a, fmt.Errorf("find artifact: %w", err)
	}
	return a, nil
}
func (s *Store) SetArtifactState(ctx context.Context, tx *sql.Tx, tenantID, id, from, to, location string, version int64, now time.Time) error {
	res, err := tx.ExecContext(ctx, "UPDATE artifacts SET state=?,current_location=?,version=version+1 WHERE tenant_id=? AND id=? AND state=? AND version=?", to, location, tenantID, id, from, version)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
func (s *Store) ArtifactHasOpenIncidents(ctx context.Context, tx *sql.Tx, tenantID, id string) (bool, error) {
	var n int
	err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM incidents WHERE tenant_id=? AND artifact_id=? AND state<>?", tenantID, id, domain.IncidentClosed).Scan(&n)
	return n > 0, err
}
