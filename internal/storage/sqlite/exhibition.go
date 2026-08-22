package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"time"
)

func (s *Store) InsertVenue(ctx context.Context, v domain.Venue) error {
	_, err := s.Exec(ctx, "INSERT INTO venues(id,tenant_id,name,timezone,status,created_at) VALUES(?,?,?,?,?,?)", v.ID, v.TenantID, v.Name, v.Timezone, v.Status, v.CreatedAt)
	return err
}
func (s *Store) InsertCase(ctx context.Context, c domain.DisplayCase) error {
	_, err := s.Exec(ctx, "INSERT INTO display_cases(id,venue_id,code,capacity,environment_class,state,version) VALUES(?,?,?,?,?,?,?)", c.ID, c.VenueID, c.Code, c.Capacity, c.EnvironmentClass, c.State, c.Version)
	return err
}
func (s *Store) InsertExhibition(ctx context.Context, e domain.Exhibition) error {
	_, err := s.Exec(ctx, "INSERT INTO exhibitions(id,tenant_id,title,venue_id,state,version,opens_at,closes_at,created_by,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?)", e.ID, e.TenantID, e.Title, e.VenueID, e.State, e.Version, e.OpensAt, e.ClosesAt, e.CreatedBy, e.CreatedAt, e.UpdatedAt)
	return err
}
func (s *Store) FindExhibition(ctx context.Context, tenantID, id string) (domain.Exhibition, error) {
	var e domain.Exhibition
	var state string
	err := s.QueryRow(ctx, "SELECT id,tenant_id,title,COALESCE(venue_id,''),state,version,opens_at,closes_at,created_by,created_at,updated_at FROM exhibitions WHERE tenant_id=? AND id=?", tenantID, id).Scan(&e.ID, &e.TenantID, &e.Title, &e.VenueID, &state, &e.Version, &e.OpensAt, &e.ClosesAt, &e.CreatedBy, &e.CreatedAt, &e.UpdatedAt)
	if err == sql.ErrNoRows {
		return e, domain.ErrNotFound
	}
	if err != nil {
		return e, fmt.Errorf("find exhibition: %w", err)
	}
	e.State = domain.ExhibitionState(state)
	return e, nil
}
func (s *Store) TransitionExhibition(ctx context.Context, tx *sql.Tx, tenantID, id string, from, to domain.ExhibitionState, version int64, now time.Time) error {
	if !from.Next(to) {
		return fmt.Errorf("%w: exhibition %s to %s", domain.ErrState, from, to)
	}
	res, err := tx.ExecContext(ctx, "UPDATE exhibitions SET state=?,version=version+1,updated_at=? WHERE tenant_id=? AND id=? AND state=? AND version=?", to, now, tenantID, id, from, version)
	if err != nil {
		return fmt.Errorf("transition exhibition: %w", err)
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
func (s *Store) CasesForExhibition(ctx context.Context, tenantID, id string) ([]domain.DisplayAssignment, error) {
	rows, err := s.Query(ctx, `SELECT da.id,da.exhibition_id,da.case_id,da.artifact_id,da.state,da.assigned_by,da.version,da.assigned_at,da.released_at FROM display_assignments da JOIN exhibitions e ON e.id=da.exhibition_id WHERE e.tenant_id=? AND e.id=? ORDER BY da.assigned_at,da.id`, tenantID, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.DisplayAssignment
	for rows.Next() {
		var a domain.DisplayAssignment
		if err := rows.Scan(&a.ID, &a.ExhibitionID, &a.CaseID, &a.ArtifactID, &a.State, &a.AssignedBy, &a.Version, &a.AssignedAt, &a.ReleasedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
