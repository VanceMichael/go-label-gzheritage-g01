package venue

import (
	"context"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"strings"
)

type Service struct{ store *sqlite.Store }

func New(store *sqlite.Store) *Service { return &Service{store: store} }
func (s *Service) Create(ctx context.Context, tenant, name, timezone string) (domain.Venue, error) {
	if strings.TrimSpace(name) == "" {
		return domain.Venue{}, domain.ErrInvalid
	}
	if _, err := domain.BusinessLocation(timezone); err != nil {
		return domain.Venue{}, fmt.Errorf("%w: timezone", domain.ErrInvalid)
	}
	v := domain.Venue{ID: id.New(), TenantID: tenant, Name: name, Timezone: timezone, Status: "active", CreatedAt: s.store.Now()}
	if err := s.store.InsertVenue(ctx, v); err != nil {
		return v, err
	}
	return v, nil
}
func (s *Service) AddCase(ctx context.Context, venueID, code, environment string, capacity int) (domain.DisplayCase, error) {
	if capacity < 1 || code == "" {
		return domain.DisplayCase{}, domain.ErrInvalid
	}
	c := domain.DisplayCase{ID: id.New(), VenueID: venueID, Code: code, Capacity: capacity, EnvironmentClass: environment, State: "available", Version: 1}
	if err := s.store.InsertCase(ctx, c); err != nil {
		return c, err
	}
	return c, nil
}
