package incident

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
)

type Service struct{ store *sqlite.Store }

func New(store *sqlite.Store) *Service { return &Service{store: store} }
func (s *Service) Open(ctx context.Context, tenantID, exhibitionID, artifactID, kind, severity, description, actor string) (domain.Incident, error) {
	i := domain.Incident{ID: id.New(), TenantID: tenantID, ExhibitionID: exhibitionID, ArtifactID: artifactID, Kind: kind, Severity: severity, State: domain.IncidentOpen, Description: description, OpenedBy: actor, Version: 1, CreatedAt: s.store.Now()}
	if err := s.store.InsertIncident(ctx, i); err != nil {
		return i, err
	}
	return i, nil
}
func (s *Service) Transition(ctx context.Context, tenantID, id string, to domain.IncidentState, actor string, evidence []string) (domain.Incident, error) {
	i, err := s.store.FindIncident(ctx, tenantID, id)
	if err != nil {
		return i, err
	}
	err = s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		if to == domain.IncidentClosed && len(evidence) == 0 {
			return fmt.Errorf("%w: closure evidence required", domain.ErrInvalid)
		}
		if err := s.store.TransitionIncident(ctx, tx, i, to, actor, s.store.Now()); err != nil {
			return err
		}
		for _, key := range evidence {
			if err := s.store.AddEvidence(ctx, tx, id, key, "verified", actor, s.store.Now()); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return i, err
	}
	i.State = to
	i.Version++
	return i, nil
}
