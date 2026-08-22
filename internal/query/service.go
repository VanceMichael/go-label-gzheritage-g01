package query

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
)

type Service struct{ store *sqlite.Store }

func New(store *sqlite.Store) *Service { return &Service{store: store} }
func (s *Service) Artifact(ctx context.Context, tenantID, id string) (domain.Artifact, error) {
	return s.store.FindArtifact(ctx, tenantID, id)
}
func (s *Service) Loan(ctx context.Context, tenantID, id string) (domain.LoanRequest, []domain.LoanItem, error) {
	return s.store.FindLoan(ctx, tenantID, id)
}
func (s *Service) Incident(ctx context.Context, tenantID, id string) (domain.Incident, error) {
	return s.store.FindIncident(ctx, tenantID, id)
}
