package config_test

import (
	"github.com/VanceMichael/gzheritage/internal/config"
	"testing"
	"time"
)

func TestLoadUsesSafeDefaults(t *testing.T) {
	c := config.Load(func(string) string { return "" })
	if c.Addr != " :8080" && c.Addr != ":8080" {
		t.Fatalf("addr=%q", c.Addr)
	}
	if c.SessionTTL != 8*time.Hour {
		t.Fatalf("ttl=%s", c.SessionTTL)
	}
}
func TestLoadRejectsInvalidDuration(t *testing.T) {
	c := config.Load(func(k string) string {
		if k == "GZHERITAGE_WORKER_INTERVAL" {
			return "bad"
		}
		return ""
	})
	if c.WorkerInterval <= 0 {
		t.Fatal("worker interval must remain positive")
	}
}
