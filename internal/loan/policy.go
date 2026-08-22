package loan

import (
	"context"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"time"
)

type Policy struct {
	store       *sqlite.Store
	MaximumDays int
	Clock       domain.Clock
}

func NewPolicy(store *sqlite.Store, maximum int, clock domain.Clock) *Policy {
	if maximum < 1 {
		maximum = 90
	}
	if clock == nil {
		clock = domain.RealClock{}
	}
	return &Policy{store: store, MaximumDays: maximum, Clock: clock}
}
func (p *Policy) ValidateRequest(ctx context.Context, tenant, exhibition string, due time.Time, artifactIDs []string) error {
	if exhibition == "" || len(artifactIDs) == 0 {
		return domain.ErrInvalid
	}
	if err := domain.RequireFuture(p.Clock.Now(), due); err != nil {
		return err
	}
	if due.After(p.Clock.Now().AddDate(0, 0, p.MaximumDays)) {
		return fmt.Errorf("%w: loan too long", domain.ErrInvalid)
	}
	seen := map[string]bool{}
	for _, id := range artifactIDs {
		if id == "" || seen[id] {
			return fmt.Errorf("%w: duplicate artifact", domain.ErrInvalid)
		}
		seen[id] = true
		a, err := p.store.FindArtifact(ctx, tenant, id)
		if err != nil {
			return err
		}
		if a.State != "available" {
			return fmt.Errorf("%w: artifact unavailable", domain.ErrState)
		}
	}
	return nil
}
func (p *Policy) CanDisplay(a domain.Artifact, environment string) bool {
	if a.Sensitivity == "critical" {
		return environment == "vault"
	}
	if a.Sensitivity == "high" {
		return environment == "stable" || environment == "vault"
	}
	return environment != "unsafe"
}
func (p *Policy) CanReturn(state domain.LoanState) bool { return state == domain.LoanReturning }
func (p *Policy) NextRetry(attempt int, now time.Time) time.Time {
	if attempt < 0 {
		attempt = 0
	}
	backoff := time.Second * time.Duration(1<<min(attempt, 6))
	return now.Add(backoff)
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
