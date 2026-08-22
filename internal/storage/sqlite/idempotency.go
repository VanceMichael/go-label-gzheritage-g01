package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"time"
)

type IdempotentResponse struct {
	Status    int
	Body      json.RawMessage
	CreatedAt time.Time
}

func (s *Store) ReadIdempotency(ctx context.Context, tenant, operation, key string) (IdempotentResponse, error) {
	var out IdempotentResponse
	var body string
	err := s.QueryRow(ctx, "SELECT response_json,created_at FROM idempotency_records WHERE tenant_id=? AND operation=? AND idem_key=?", tenant, operation, key).Scan(&body, &out.CreatedAt)
	if err == sql.ErrNoRows {
		return out, domain.ErrNotFound
	}
	if err != nil {
		return out, err
	}
	out.Body = json.RawMessage(body)
	out.Status = 200
	return out, nil
}
func (s *Store) SaveIdempotency(ctx context.Context, tenant, operation, key string, status int, body any, now time.Time) (bool, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return false, fmt.Errorf("encode idempotent body: %w", err)
	}
	var inserted bool
	err = s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO idempotency_records(tenant_id,operation,idem_key,response_json,created_at) VALUES(?,?,?,?,?)", tenant, operation, key, string(raw), now)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		inserted = n == 1
		return nil
	})
	return inserted, err
}
func (s *Store) DeleteIdempotency(ctx context.Context, tenant, operation, key string) error {
	res, err := s.Exec(ctx, "DELETE FROM idempotency_records WHERE tenant_id=? AND operation=? AND idem_key=?", tenant, operation, key)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
func (s *Store) PruneIdempotency(ctx context.Context, before time.Time) (int64, error) {
	res, err := s.Exec(ctx, "DELETE FROM idempotency_records WHERE created_at<?", before)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
func (s *Store) IdempotencyExists(ctx context.Context, tenant, operation, key string) bool {
	var n int
	if err := s.QueryRow(ctx, "SELECT COUNT(*) FROM idempotency_records WHERE tenant_id=? AND operation=? AND idem_key=?", tenant, operation, key).Scan(&n); err != nil {
		return false
	}
	return n == 1
}
