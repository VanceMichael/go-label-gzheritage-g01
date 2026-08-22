package loan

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
func (s *Service) Create(ctx context.Context, tenantID, exhibitionID, lender, idem string, due time.Time, artifactIDs []string, actor, requestID string) (domain.LoanRequest, error) {
	if len(artifactIDs) == 0 || idem == "" || !due.After(s.store.Now()) {
		return domain.LoanRequest{}, domain.ErrInvalid
	}
	l := domain.LoanRequest{ID: id.New(), TenantID: tenantID, ExhibitionID: exhibitionID, LenderName: lender, State: domain.LoanRequested, DueAt: due, IdempotencyKey: idem, Version: 1, CreatedAt: s.store.Now(), UpdatedAt: s.store.Now()}
	items := make([]domain.LoanItem, len(artifactIDs))
	for n, a := range artifactIDs {
		items[n] = domain.LoanItem{ID: id.New(), LoanID: l.ID, ArtifactID: a, State: "pending", SequenceNo: n + 1}
	}
	err := s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		ok, err := s.store.UpsertIdempotency(ctx, tx, tenantID, "loan.create", idem, l.ID, s.store.Now())
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrAlreadyExists
		}
		for _, a := range artifactIDs {
			var state string
			if err := tx.QueryRowContext(ctx, "SELECT state FROM artifacts WHERE tenant_id=? AND id=?", tenantID, a).Scan(&state); err != nil {
				return fmt.Errorf("check artifact: %w", err)
			}
			if state != "available" {
				return fmt.Errorf("%w: artifact %s", domain.ErrState, a)
			}
		}
		if err := s.store.InsertLoan(ctx, tx, l, items); err != nil {
			return err
		}
		return s.audit(ctx, tx, tenantID, actor, requestID, "loan.create", "loan", l.ID, "success", map[string]any{"items": len(items)})
	})
	if err != nil {
		return l, err
	}
	return l, nil
}
func (s *Service) Approve(ctx context.Context, tenantID, id, actor, requestID string) (domain.LoanRequest, error) {
	l, items, err := s.store.FindLoan(ctx, tenantID, id)
	if err != nil {
		return l, err
	}
	err = s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		if err := s.store.TransitionLoan(ctx, tx, tenantID, id, l.State, domain.LoanApproved, l.Version, s.store.Now()); err != nil {
			return err
		}
		for _, i := range items {
			if _, err := tx.ExecContext(ctx, "UPDATE artifacts SET state='reserved',version=version+1 WHERE tenant_id=? AND id=? AND state='available'", tenantID, i.ArtifactID); err != nil {
				return err
			}
		}
		return s.audit(ctx, tx, tenantID, actor, requestID, "loan.approve", "loan", id, "success", map[string]any{"items": len(items)})
	})
	if err != nil {
		return l, err
	}
	l.State = domain.LoanApproved
	l.Version++
	return l, nil
}

func (s *Service) Dispatch(ctx context.Context, tenantID, id, actor, requestID string) (domain.LoanRequest, error) {
	l, _, err := s.store.FindLoan(ctx, tenantID, id)
	if err != nil {
		return l, err
	}
	err = s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		if err := s.store.TransitionLoan(ctx, tx, tenantID, id, l.State, domain.LoanInTransit, l.Version, s.store.Now()); err != nil {
			return err
		}
		return s.audit(ctx, tx, tenantID, actor, requestID, "loan.dispatch", "loan", id, "success", nil)
	})
	if err != nil {
		return l, err
	}
	l.State = domain.LoanInTransit
	l.Version++
	return l, nil
}
func (s *Service) ReceiveBatch(ctx context.Context, tenantID, loanID, actor, requestID string, checks map[string]string) (domain.LoanRequest, error) {
	l, items, err := s.store.FindLoan(ctx, tenantID, loanID)
	if err != nil {
		return l, err
	}
	if l.State != domain.LoanInTransit && l.State != domain.LoanApproved {
		return l, domain.ErrState
	}
	err = s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		for _, i := range items {
			if checks[i.ArtifactID] != "pass" {
				return fmt.Errorf("%w: inspection for %s", domain.ErrInvalid, i.ArtifactID)
			}
			if _, err := tx.ExecContext(ctx, "UPDATE loan_items SET state='received' WHERE id=? AND state='pending'", i.ID); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "UPDATE artifacts SET state='received',current_location='receiving',version=version+1 WHERE tenant_id=? AND id=?", tenantID, i.ArtifactID); err != nil {
				return err
			}
		}
		if err := s.store.TransitionLoan(ctx, tx, tenantID, loanID, l.State, domain.LoanReceived, l.Version, s.store.Now()); err != nil {
			return err
		}
		return s.audit(ctx, tx, tenantID, actor, requestID, "loan.receive", "loan", loanID, "success", map[string]any{"checked": len(items)})
	})
	if err != nil {
		return l, err
	}
	l.State = domain.LoanReceived
	l.Version++
	return l, nil
}
func (s *Service) Return(ctx context.Context, tenantID, loanID, actor, requestID string) (domain.LoanRequest, error) {
	l, items, err := s.store.FindLoan(ctx, tenantID, loanID)
	if err != nil {
		return l, err
	}
	err = s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		open, err := s.store.LoanHasUnclosedIncidents(ctx, tx, tenantID, loanID)
		if err != nil {
			return err
		}
		if open {
			return fmt.Errorf("%w: unresolved incident", domain.ErrState)
		}
		if err := s.store.TransitionLoan(ctx, tx, tenantID, loanID, l.State, domain.LoanReturning, l.Version, s.store.Now()); err != nil {
			return err
		}
		for _, i := range items {
			if _, err := tx.ExecContext(ctx, "UPDATE artifacts SET state='returning',current_location='return dock',version=version+1 WHERE id=? AND tenant_id=?", i.ArtifactID, tenantID); err != nil {
				return err
			}
		}
		return s.audit(ctx, tx, tenantID, actor, requestID, "loan.return", "loan", loanID, "success", map[string]any{"items": len(items)})
	})
	if err != nil {
		return l, err
	}
	l.State = domain.LoanReturning
	l.Version++
	return l, nil
}
func (s *Service) CompleteReturn(ctx context.Context, tenantID, loanID, actor, requestID string) (domain.LoanRequest, error) {
	l, items, err := s.store.FindLoan(ctx, tenantID, loanID)
	if err != nil {
		return l, err
	}
	err = s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		if err := s.store.TransitionLoan(ctx, tx, tenantID, loanID, l.State, domain.LoanReturned, l.Version, s.store.Now()); err != nil {
			return err
		}
		for _, i := range items {
			if _, err := tx.ExecContext(ctx, "UPDATE artifacts SET state='available',current_location=NULL,version=version+1 WHERE id=? AND tenant_id=? AND state='reserved'", i.ArtifactID, tenantID); err != nil {
				return err
			}
		}
		return s.audit(ctx, tx, tenantID, actor, requestID, "loan.return.complete", "loan", loanID, "success", nil)
	})
	if err != nil {
		return l, err
	}
	l.State = domain.LoanReturned
	l.Version++
	return l, nil
}
func (s *Service) audit(ctx context.Context, tx *sql.Tx, tenant, actor, request, action, typ, obj, outcome string, details map[string]any) error {
	raw, _ := json.Marshal(details)
	return s.store.AddAudit(ctx, tx, domain.AuditEvent{ID: id.New(), TenantID: tenant, ActorID: actor, RequestID: request, Action: action, ObjectType: typ, ObjectID: obj, Outcome: outcome, DetailsJSON: string(raw), CreatedAt: s.store.Now()})
}
