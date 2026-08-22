package retention_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/retention"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
	"time"
)

func TestSessionCleanupRemovesExpiredOrRevokedSessions(t *testing.T) {
	f := testsupport.New(t)
	now := f.Store.Now()
	past := now.Add(-time.Hour)
	if _, err := f.Store.Exec(context.Background(), "INSERT INTO sessions(id,user_id,token_hash,expires_at,created_at) VALUES(?,?,?,?,?)", id.New(), f.User.ID, "expired", past, now); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Store.Exec(context.Background(), "INSERT INTO sessions(id,user_id,token_hash,expires_at,revoked_at,created_at) VALUES(?,?,?,?,?,?)", id.New(), f.User.ID, "revoked", now.Add(time.Hour), past, now); err != nil {
		t.Fatal(err)
	}
	removed, err := retention.New(f.Store).PurgeExpiredSessions(context.Background(), now)
	if err != nil {
		t.Fatal(err)
	}
	if removed != 2 {
		t.Fatalf("removed=%d", removed)
	}
	_ = domain.ErrNotFound
}
