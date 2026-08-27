package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/VanceMichael/gzheritage/internal/domain"
)

func (s *Store) InsertTenant(ctx context.Context, tx *sql.Tx, t domain.Tenant) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO tenants(id,name,timezone,created_at) VALUES(?,?,?,?)", t.ID, t.Name, t.Timezone, t.CreatedAt)
	return err
}
func (s *Store) InsertUser(ctx context.Context, tx *sql.Tx, u domain.User, passwordHash string) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO users(id,tenant_id,email,display_name,role,password_hash,active,created_at) VALUES(?,?,?,?,?,?,1,?)", u.ID, u.TenantID, u.Email, u.DisplayName, u.Role, passwordHash, u.CreatedAt)
	return err
}
func (s *Store) FindUserByEmail(ctx context.Context, tenantID, email string) (domain.User, string, error) {
	var u domain.User
	var role, hash string
	var active int
	if tenantID == "" {
		return u, "", domain.ErrInvalid
	}
	err := s.QueryRow(ctx, "SELECT id,tenant_id,email,display_name,role,password_hash,active,created_at FROM users WHERE tenant_id=? AND email=?", tenantID, email).Scan(&u.ID, &u.TenantID, &u.Email, &u.DisplayName, &role, &hash, &active, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return u, "", domain.ErrNotFound
	}
	if err != nil {
		return u, "", fmt.Errorf("find user: %w", err)
	}
	u.Role = domain.Role(role)
	u.Active = active == 1
	return u, hash, nil
}
func (s *Store) InsertSession(ctx context.Context, sess domain.Session) error {
	_, err := s.Exec(ctx, "INSERT INTO sessions(id,user_id,token_hash,expires_at,created_at) VALUES(?,?,?,?,?)", sess.ID, sess.UserID, sess.TokenHash, sess.ExpiresAt, sess.CreatedAt)
	return err
}
func (s *Store) FindSessionUser(ctx context.Context, tokenHash string, now time.Time) (domain.User, error) {
	var u domain.User
	var role string
	var active int
	err := s.QueryRow(ctx, `SELECT u.id,u.tenant_id,u.email,u.display_name,u.role,u.active,u.created_at FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=? AND s.revoked_at IS NULL AND s.expires_at>?`, tokenHash, now).Scan(&u.ID, &u.TenantID, &u.Email, &u.DisplayName, &role, &active, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return u, domain.ErrNotFound
	}
	if err != nil {
		return u, fmt.Errorf("find session: %w", err)
	}
	u.Role = domain.Role(role)
	u.Active = active == 1
	return u, nil
}
func (s *Store) RevokeSession(ctx context.Context, tokenHash string, at time.Time) error {
	res, err := s.Exec(ctx, "UPDATE sessions SET revoked_at=? WHERE token_hash=? AND revoked_at IS NULL", at, tokenHash)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
