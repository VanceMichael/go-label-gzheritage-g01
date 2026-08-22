package outbox

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"time"
)

type Service struct{ store *sqlite.Store }

func New(store *sqlite.Store) *Service { return &Service{store: store} }
func (s *Service) Enqueue(ctx context.Context, tx *sql.Tx, tenant, topic, payload string, when time.Time) error {
	return s.store.AddOutbox(ctx, tx, domain.OutboxMessage{ID: id.New(), TenantID: tenant, Topic: topic, PayloadJSON: payload, State: "pending", AvailableAt: &when, CreatedAt: &when})
}
func (s *Service) Claim(ctx context.Context, owner string, now time.Time) (domain.OutboxMessage, error) {
	return s.store.ClaimOutbox(ctx, owner, now, now.Add(30*time.Second))
}
func (s *Service) Mark(ctx context.Context, id, owner string, ok bool, errText string, now time.Time) error {
	return s.store.MarkOutbox(ctx, id, owner, ok, errText, now, now.Add(time.Minute))
}
