package conservation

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
func (s *Service) Open(ctx context.Context, tenantID, artifactID, loanID string) (domain.ConservationCase, error) {
	c := domain.ConservationCase{ID: id.New(), TenantID: tenantID, ArtifactID: artifactID, LoanID: loanID, State: "open", Version: 1, OpenedAt: s.store.Now()}
	if err := s.store.InsertConservation(ctx, c); err != nil {
		return c, err
	}
	return c, nil
}
func (s *Service) Claim(ctx context.Context, tenantID, caseID, worker string, lease time.Duration) (domain.ConservationCase, error) {
	c, err := s.store.FindConservation(ctx, tenantID, caseID)
	if err != nil {
		return c, err
	}
	token := id.New()
	until := s.store.Now().Add(lease)
	if err := s.store.ClaimConservation(ctx, tenantID, caseID, worker, token, until, c.Version, s.store.Now()); err != nil {
		return c, err
	}
	c.State = "claimed"
	c.AssignedTo = worker
	c.LeaseToken = token
	c.LeaseUntil = &until
	c.Version++
	return c, nil
}
func (s *Service) Complete(ctx context.Context, tenantID, caseID, worker, token string) (domain.ConservationCase, error) {
	c, err := s.store.FindConservation(ctx, tenantID, caseID)
	if err != nil {
		return c, err
	}
	c.AssignedTo = worker
	c.LeaseToken = token
	err = s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		if err := s.store.CompleteConservation(ctx, tx, c, s.store.Now()); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE artifacts SET state='conserved',version=version+1 WHERE tenant_id=? AND id=? AND state IN ('received','under_review')", tenantID, c.ArtifactID); err != nil {
			return fmt.Errorf("update artifact after conservation: %w", err)
		}
		return nil
	})
	if err != nil {
		return c, err
	}
	c.State = "completed"
	c.Version++
	now := s.store.Now()
	c.CompletedAt = &now
	return c, nil
}
func (s *Service) Cancel(ctx context.Context, tenantID, caseID string) error {
	_, err := s.store.Exec(ctx, "UPDATE conservation_cases SET state='cancelled',lease_token=NULL,lease_until=NULL,version=version+1 WHERE tenant_id=? AND id=? AND state='open'", tenantID, caseID)
	return err
}
