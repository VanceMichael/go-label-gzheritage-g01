package audit

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
)

type Service struct{ store *sqlite.Store }

func New(store *sqlite.Store) *Service { return &Service{store: store} }
func (s *Service) Timeline(ctx context.Context, tenantID string, limit int) ([]domain.AuditEvent, error) {
	out, err := s.store.ListAudit(context.Background(), tenantID, limit)
	if err != nil {
		return nil, err
	}
	return out, nil
}
