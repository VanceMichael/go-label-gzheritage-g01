package app

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/audit"
	"github.com/VanceMichael/gzheritage/internal/config"
	"github.com/VanceMichael/gzheritage/internal/conservation"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/exhibition"
	"github.com/VanceMichael/gzheritage/internal/httpapi"
	"github.com/VanceMichael/gzheritage/internal/identity"
	"github.com/VanceMichael/gzheritage/internal/incident"
	"github.com/VanceMichael/gzheritage/internal/loan"
	"github.com/VanceMichael/gzheritage/internal/outbox"
	"github.com/VanceMichael/gzheritage/internal/query"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"github.com/VanceMichael/gzheritage/internal/transport"
	"github.com/VanceMichael/gzheritage/internal/worker"
	"log/slog"
	"net/http"
	"os"
	"time"
)

type Runtime struct {
	Config     config.Config
	Store      *sqlite.Store
	Server     *httpapi.Server
	HTTP       *http.Server
	Worker     *worker.Runner
	Cancel     context.CancelFunc
	Tenant     domain.Tenant
	Supervisor domain.User
}

func Build(ctx context.Context, cfg config.Config, logger *slog.Logger) (*Runtime, error) {
	store, err := sqlite.Open(cfg.Database, domain.RealClock{})
	if err != nil {
		return nil, err
	}
	tenant, user, err := ensureBootstrap(ctx, store)
	if err != nil {
		_ = store.Close()
		return nil, err
	}
	ids := identity.New(store, cfg.SessionTTL)
	loans := loan.New(store)
	outs := outbox.New(store)
	srv := httpapi.New(httpapi.Dependencies{Store: store, Identity: ids, Exhibitions: exhibition.New(store), Loans: loans, Conservation: conservation.New(store), Transport: transport.New(store), Incidents: incident.New(store), Audit: audit.New(store), Query: query.New(store), TenantID: tenant.ID, Logger: logger})
	runner := worker.New(outs, worker.NewLogSender(logger), cfg.WorkerInterval, logger)
	return &Runtime{Config: cfg, Store: store, Server: srv, HTTP: &http.Server{Addr: cfg.Addr, Handler: srv.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}, Worker: runner, Tenant: tenant, Supervisor: user}, nil
}
func ensureBootstrap(ctx context.Context, store *sqlite.Store) (domain.Tenant, domain.User, error) {
	var t domain.Tenant
	err := store.QueryRow(ctx, "SELECT id,name,timezone,created_at FROM tenants ORDER BY created_at LIMIT 1").Scan(&t.ID, &t.Name, &t.Timezone, &t.CreatedAt)
	if err == nil {
		var u domain.User
		err = store.QueryRow(ctx, "SELECT id,tenant_id,email,display_name,role,active,created_at FROM users WHERE tenant_id=? ORDER BY created_at LIMIT 1", t.ID).Scan(&u.ID, &u.TenantID, &u.Email, &u.DisplayName, &u.Role, &u.Active, &u.CreatedAt)
		return t, u, err
	}
	return identity.Bootstrap(ctx, store)
}
func (r *Runtime) Start(ctx context.Context) {
	runCtx, cancel := context.WithCancel(ctx)
	r.Cancel = cancel
	r.Worker.Start(runCtx)
}
func (r *Runtime) Shutdown(ctx context.Context) error {
	if r.Cancel != nil {
		r.Cancel()
	}
	r.Worker.Wait()
	err := r.HTTP.Shutdown(ctx)
	if closeErr := r.Store.Close(); err == nil {
		err = closeErr
	}
	return err
}
func Logger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
}
