package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
)

type TransactionReport struct {
	Committed bool
	Rows      int64
}

func (s *Store) UpdateArtifactAndAudit(ctx context.Context, tenant, artifactID, from, to, actor, request string, version int64) (TransactionReport, error) {
	report := TransactionReport{}
	err := s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		if err := s.SetArtifactState(ctx, tx, tenant, artifactID, from, to, "", version, s.Now()); err != nil {
			return err
		}
		if err := s.AddAudit(ctx, tx, domain.AuditEvent{ID: newID(), TenantID: tenant, ActorID: actor, RequestID: request, Action: "artifact.state", ObjectType: "artifact", ObjectID: artifactID, Outcome: "success", DetailsJSON: fmt.Sprintf(`{"from":%q,"to":%q}`, from, to), CreatedAt: s.Now()}); err != nil {
			return err
		}
		report.Rows = 2
		return nil
	})
	if err == nil {
		report.Committed = true
	}
	return report, err
}
func (s *Store) WithReadSnapshot(ctx context.Context, fn func(*sql.Tx) error) error {
	return s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error { return fn(tx) })
}
