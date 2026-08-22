package maintenance

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/retention"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"time"
)

type Service struct{ retention *retention.Service }

func New(store *sqlite.Store) *Service { return &Service{retention: retention.New(store)} }

type Report struct{ Sessions, Incidents int64 }

func (s *Service) Run(ctx context.Context, tenant string, now time.Time) (Report, error) {
	sessions, err := s.retention.PurgeExpiredSessions(ctx, now)
	if err != nil {
		return Report{}, err
	}
	incidents, err := s.retention.ArchiveClosedIncidents(ctx, tenant, now.Add(-365*24*time.Hour))
	if err != nil {
		return Report{}, err
	}
	return Report{Sessions: sessions, Incidents: incidents}, nil
}
func (s *Service) BeforeShutdown(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
