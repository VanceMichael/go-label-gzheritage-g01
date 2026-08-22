package exhibition

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"time"
)

type Service struct{ store *sqlite.Store }

func New(store *sqlite.Store) *Service { return &Service{store: store} }
func (s *Service) Create(ctx context.Context, tenantID, title, venueID, actor string, opens, closes time.Time) (domain.Exhibition, error) {
	if title == "" || !closes.After(opens) {
		return domain.Exhibition{}, domain.ErrInvalid
	}
	e := domain.Exhibition{ID: id.New(), TenantID: tenantID, Title: title, VenueID: venueID, State: domain.ExhibitionDraft, Version: 1, OpensAt: opens, ClosesAt: closes, CreatedBy: actor, CreatedAt: s.store.Now(), UpdatedAt: s.store.Now()}
	if err := s.store.InsertExhibition(ctx, e); err != nil {
		return e, fmt.Errorf("create exhibition: %w", err)
	}
	return e, nil
}
func (s *Service) Transition(ctx context.Context, tenantID, eid string, target domain.ExhibitionState, actor, requestID string) (domain.Exhibition, error) {
	e, err := s.store.FindExhibition(ctx, tenantID, eid)
	if err != nil {
		return e, err
	}
	err = s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		if target == domain.ExhibitionArchived {
			var n int
			if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM loan_requests WHERE tenant_id=? AND exhibition_id=? AND state NOT IN ('returned','cancelled')", tenantID, eid).Scan(&n); err != nil {
				return err
			}
			if n > 0 {
				return fmt.Errorf("%w: active loans", domain.ErrState)
			}
			if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM incidents WHERE tenant_id=? AND exhibition_id=? AND state<>'closed'", tenantID, eid).Scan(&n); err != nil {
				return err
			}
			if n > 0 {
				return fmt.Errorf("%w: open incidents", domain.ErrState)
			}
		}
		if err := s.store.TransitionExhibition(ctx, tx, tenantID, eid, e.State, target, e.Version, s.store.Now()); err != nil {
			return err
		}
		return s.audit(ctx, tx, tenantID, actor, requestID, "exhibition.transition", "exhibition", eid, "success", map[string]any{"from": e.State, "to": target})
	})
	if err != nil {
		return e, err
	}
	e.State = target
	e.Version++
	return e, nil
}
func (s *Service) Archive(ctx context.Context, tenantID, eid, actor, requestID string) (domain.Exhibition, error) {
	return s.Transition(ctx, tenantID, eid, domain.ExhibitionArchived, actor, requestID)
}
func (s *Service) audit(ctx context.Context, tx *sql.Tx, tenant, actor, request, action, typ, obj, outcome string, details map[string]any) error {
	raw, _ := json.Marshal(details)
	return s.store.AddAudit(ctx, tx, domain.AuditEvent{ID: id.New(), TenantID: tenant, ActorID: actor, RequestID: request, Action: action, ObjectType: typ, ObjectID: obj, Outcome: outcome, DetailsJSON: string(raw), CreatedAt: s.store.Now()})
}
