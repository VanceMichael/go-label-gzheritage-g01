package identity

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/id"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"time"
)

func Bootstrap(ctx context.Context, store *sqlite.Store) (domain.Tenant, domain.User, error) {
	var tenant domain.Tenant
	err := store.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		tenant = domain.Tenant{ID: id.New(), Name: "Guangzhou Heritage Museum", Timezone: "Asia/Shanghai", CreatedAt: store.Now()}
		if err := store.InsertTenant(ctx, tx, tenant); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return tenant, domain.User{}, fmt.Errorf("bootstrap tenant: %w", err)
	}
	svc := New(store, 8*time.Hour)
	u, err := svc.CreateUser(ctx, tenant.ID, "supervisor@gzheritage.local", "Exhibition Supervisor", domain.RoleAdmin, "heritage-demo")
	return tenant, u, err
}
