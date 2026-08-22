package artifact

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"strings"
	"time"
)

type Service struct{ store *sqlite.Store }

func New(store *sqlite.Store) *Service { return &Service{store: store} }
func (s *Service) Register(ctx context.Context, tenant, code, title, sensitivity, owner string) (domain.Artifact, error) {
	code = strings.TrimSpace(code)
	title = strings.TrimSpace(title)
	if code == "" || title == "" || owner == "" {
		return domain.Artifact{}, domain.ErrInvalid
	}
	a := domain.Artifact{ID: id.New(), TenantID: tenant, InventoryCode: code, Title: title, Sensitivity: sensitivity, OwnerName: owner, State: "available", Version: 1, CreatedAt: s.store.Now()}
	if err := s.store.InsertArtifact(ctx, a); err != nil {
		return a, fmt.Errorf("register artifact: %w", err)
	}
	return a, nil
}
func (s *Service) Reserve(ctx context.Context, tenant, artifactID, reason string) (domain.Artifact, error) {
	a, err := s.store.FindArtifact(ctx, tenant, artifactID)
	if err != nil {
		return a, err
	}
	if a.State != "available" && a.State != "received" {
		return a, fmt.Errorf("%w: artifact %s is %s", domain.ErrState, artifactID, a.State)
	}
	err = s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		return s.store.SetArtifactState(ctx, tx, tenant, artifactID, "available", "reserved", a.CurrentLocation, a.Version, s.store.Now())
	})
	if err != nil {
		return a, err
	}
	a.State = "reserved"
	a.Version++
	return a, nil
}
func (s *Service) Move(ctx context.Context, tenant, id, from, to string, version int64, at time.Time) (domain.Artifact, error) {
	a, err := s.store.FindArtifact(ctx, tenant, id)
	if err != nil {
		return a, err
	}
	if from != "" && a.State != from {
		return a, domain.ErrConflict
	}
	err = s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		return s.store.SetArtifactState(ctx, tx, tenant, id, a.State, to, "", version, at)
	})
	if err != nil {
		return a, err
	}
	a.State = to
	a.Version++
	return a, nil
}
