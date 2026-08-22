package operations

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"time"
)

type Reconciler struct{ store *sqlite.Store }

func New(store *sqlite.Store) *Reconciler { return &Reconciler{store: store} }

type Finding struct {
	Kind, ObjectID, Detail string
	Severity               string
}

func (r *Reconciler) CheckExhibition(ctx context.Context, tenant, exhibition string) ([]Finding, error) {
	findings := []Finding{}
	count, err := r.store.CountActiveLoans(ctx, tenant, exhibition)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		findings = append(findings, Finding{Kind: "active_loan", ObjectID: exhibition, Detail: fmt.Sprintf("%d loans remain active", count), Severity: "high"})
	}
	assignments, err := r.store.CasesForExhibition(ctx, tenant, exhibition)
	if err != nil {
		return nil, err
	}
	for _, a := range assignments {
		if a.State == "active" && a.ArtifactID == "" {
			findings = append(findings, Finding{Kind: "orphan_assignment", ObjectID: a.ID, Detail: "assignment has no artifact", Severity: "critical"})
		}
	}
	return findings, nil
}
func (r *Reconciler) RepairStaleLocations(ctx context.Context, tenant string) (int64, error) {
	var changed int64
	err := r.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, "SELECT a.id FROM artifacts a LEFT JOIN display_assignments d ON d.artifact_id=a.id AND d.state='active' WHERE a.tenant_id=? AND a.state='on_display' AND d.id IS NULL", tenant)
		if err != nil {
			return err
		}
		defer rows.Close()
		ids := []string{}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		for _, id := range ids {
			res, err := tx.ExecContext(ctx, "UPDATE artifacts SET state='received',current_location='reconciliation',version=version+1 WHERE tenant_id=? AND id=? AND state='on_display'", tenant, id)
			if err != nil {
				return err
			}
			n, _ := res.RowsAffected()
			changed += n
		}
		return nil
	})
	return changed, err
}
func (r *Reconciler) ValidateArtifactState(a domain.Artifact) error {
	switch a.State {
	case "available", "reserved", "received", "conserved", "on_display", "returning":
		return nil
	default:
		return fmt.Errorf("%w: unknown artifact state %s", domain.ErrState, a.State)
	}
}
func (r *Reconciler) StaleBefore(now time.Time, age time.Duration) time.Time { return now.Add(-age) }
