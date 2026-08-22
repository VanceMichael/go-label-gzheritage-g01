package app_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/app"
	"github.com/VanceMichael/gzheritage/internal/config"
	"log/slog"
	"testing"
)

func TestRuntimeBuildsDatabaseAndHTTPDependencies(t *testing.T) {
	cfg := config.Config{Addr: "127.0.0.1:0", Database: t.TempDir() + "/runtime.db"}
	rt, err := app.Build(context.Background(), cfg, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	if rt.Tenant.ID == "" || rt.Supervisor.ID == "" {
		t.Fatal("bootstrap missing")
	}
	if err := rt.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
}
