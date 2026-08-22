package transport

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
)

type Service struct{ store *sqlite.Store }

func New(store *sqlite.Store) *Service { return &Service{store: store} }
func (s *Service) Create(ctx context.Context, tenantID, loanID string, parties []string) (domain.TransportRun, error) {
	if len(parties) < 2 {
		return domain.TransportRun{}, domain.ErrInvalid
	}
	route, _ := json.Marshal(parties)
	t := domain.TransportRun{ID: id.New(), TenantID: tenantID, LoanID: loanID, RouteJSON: string(route), State: "planned", Version: 1, CreatedAt: s.store.Now()}
	hs := make([]domain.TransportHandoff, len(parties)-1)
	for n := range hs {
		hs[n] = domain.TransportHandoff{ID: id.New(), TransportID: t.ID, SequenceNo: n + 1, FromParty: parties[n], ToParty: parties[n+1], SealCode: fmt.Sprintf("%s-%d", t.ID, n+1), State: "pending"}
	}
	if err := s.store.InsertTransport(ctx, t, hs); err != nil {
		return t, err
	}
	return t, nil
}
func (s *Service) Start(ctx context.Context, tenantID, id string) error {
	_, err := s.store.Exec(ctx, "UPDATE transport_runs SET state='in_transit',version=version+1 WHERE tenant_id=? AND id=? AND state='planned'", tenantID, id)
	return err
}
func (s *Service) Confirm(ctx context.Context, tenantID, transportID, handoffID, seal string) (domain.TransportRun, error) {
	var t domain.TransportRun
	err := s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		if err := s.store.ConfirmHandoff(ctx, tx, tenantID, transportID, handoffID, seal, s.store.Now()); err != nil {
			return fmt.Errorf("confirm handoff: %w", err)
		}
		return nil
	})
	if err != nil {
		return t, err
	}
	t, _, err = s.store.FindTransport(ctx, tenantID, transportID)
	return t, err
}
