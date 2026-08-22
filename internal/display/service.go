package display

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"time"
)

type Service struct{ store *sqlite.Store }

func New(store *sqlite.Store) *Service { return &Service{store: store} }
func (s *Service) Assign(ctx context.Context, tenant, exhibition, caseID, artifactID, actor string) (domain.DisplayAssignment, error) {
	a := domain.DisplayAssignment{ID: id.New(), ExhibitionID: exhibition, CaseID: caseID, ArtifactID: artifactID, State: "active", AssignedBy: actor, Version: 1, AssignedAt: s.store.Now()}
	err := s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		var state string
		if err := tx.QueryRowContext(ctx, "SELECT state FROM exhibitions WHERE tenant_id=? AND id=?", tenant, exhibition).Scan(&state); err != nil {
			return err
		}
		if state != "installing" && state != "open" {
			return fmt.Errorf("%w: exhibition", domain.ErrState)
		}
		res, err := tx.ExecContext(ctx, "UPDATE display_cases SET state='occupied',version=version+1 WHERE id=? AND state='available'", caseID)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n != 1 {
			return domain.ErrCapacity
		}
		if err := s.store.InsertAssignment(ctx, tx, a); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "UPDATE artifacts SET state='on_display',current_location=? WHERE tenant_id=? AND id=? AND state IN ('received','conserved','reserved')", caseID, tenant, artifactID)
		return err
	})
	if err != nil {
		return a, err
	}
	return a, nil
}
func (s *Service) Release(ctx context.Context, tenant, assignmentID string) error {
	a, err := s.store.FindAssignment(ctx, tenant, assignmentID)
	if err != nil {
		return err
	}
	return s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		if err := s.store.ReleaseAssignment(ctx, tx, tenant, a.ID, s.store.Now()); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "UPDATE display_cases SET state='available',version=version+1 WHERE id=? AND state='occupied'", a.CaseID)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "UPDATE artifacts SET state='received',current_location='storage',version=version+1 WHERE tenant_id=? AND id=? AND state='on_display'", tenant, a.ArtifactID)
		return err
	})
}
func (s *Service) Transfer(ctx context.Context, tenant, assignmentID, destination, actor string, at time.Time) error {
	a, err := s.store.FindAssignment(ctx, tenant, assignmentID)
	if err != nil {
		return err
	}
	if _, err := s.store.Exec(ctx, "UPDATE display_cases SET state='available',version=version+1 WHERE id=? AND state='occupied'", a.CaseID); err != nil {
		return err
	}
	return s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE display_cases SET state='available',version=version+1 WHERE id=? AND state='occupied'", a.CaseID)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n != 1 {
			return domain.ErrConflict
		}
		res, err = tx.ExecContext(ctx, "UPDATE display_cases SET state='occupied',version=version+1 WHERE id=? AND state='available'", destination)
		if err != nil {
			return err
		}
		n, _ = res.RowsAffected()
		if n != 1 {
			return domain.ErrConflict
		}
		_, err = tx.ExecContext(ctx, "UPDATE display_assignments SET case_id=?,assigned_by=?,assigned_at=?,version=version+1 WHERE id=? AND state='active'", destination, actor, at, a.ID)
		return err
	})
}
