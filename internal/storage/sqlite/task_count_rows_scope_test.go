package sqlite_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/testsupport"
	"testing"
)

func TestTenantRowCountDoesNotIncludeOtherMuseum(t *testing.T) {
	f := testsupport.New(t)
	if _, err := f.Store.Exec(context.Background(), "INSERT INTO tenants(id,name,timezone,created_at) VALUES('foreign-rows','Foreign','Asia/Shanghai',?)", f.Store.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Store.Exec(context.Background(), "INSERT INTO artifacts(id,tenant_id,inventory_code,title,sensitivity,owner_name,state,version,created_at) VALUES('foreign-artifact','foreign-rows','F','Foreign','low','Foreign','available',1,?)", f.Store.Now()); err != nil {
		t.Fatal(err)
	}
	count, err := f.Store.CountRows(context.Background(), "artifacts", f.Tenant.ID)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("foreign rows=%d", count)
	}
}
