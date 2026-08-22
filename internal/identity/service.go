package identity

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	store      *sqlite.Store
	sessionTTL time.Duration
}

func New(store *sqlite.Store, ttl time.Duration) *Service {
	if ttl <= 0 {
		ttl = 8 * time.Hour
	}
	return &Service{store: store, sessionTTL: ttl}
}
func (s *Service) CreateUser(ctx context.Context, tenantID, email, name string, role domain.Role, password string) (domain.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || name == "" || len(password) < 8 || role == "" {
		return domain.User{}, domain.ErrInvalid
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}
	u := domain.User{ID: id.New(), TenantID: tenantID, Email: email, DisplayName: name, Role: role, Active: true, CreatedAt: s.store.Now()}
	if err := s.store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error { return s.store.InsertUser(ctx, tx, u, string(hash)) }); err != nil {
		return u, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}
func (s *Service) Login(ctx context.Context, tenantID, email, password string) (domain.User, string, error) {
	u, hash, err := s.store.FindUserByEmail(ctx, tenantID, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return u, "", err
	}
	if !u.Active || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return domain.User{}, "", domain.ErrForbidden
	}
	raw := id.New() + id.New()
	token := hex.EncodeToString([]byte(raw))
	sum := sha256.Sum256([]byte(token))
	sess := domain.Session{ID: id.New(), UserID: u.ID, TokenHash: hex.EncodeToString(sum[:]), ExpiresAt: s.store.Now().Add(s.sessionTTL), CreatedAt: s.store.Now()}
	if err := s.store.InsertSession(ctx, sess); err != nil {
		return u, "", fmt.Errorf("create session: %w", err)
	}
	return u, token, nil
}
func (s *Service) Authenticate(ctx context.Context, token string) (domain.User, error) {
	sum := sha256.Sum256([]byte(token))
	return s.store.FindSessionUser(ctx, hex.EncodeToString(sum[:]), s.store.Now())
}
func (s *Service) Logout(ctx context.Context, token string) error {
	sum := sha256.Sum256([]byte(token))
	return s.store.RevokeSession(ctx, hex.EncodeToString(sum[:]), s.store.Now())
}
