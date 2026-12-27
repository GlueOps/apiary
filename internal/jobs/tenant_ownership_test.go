package jobs

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// THE PRODUCTION FAILURE. Provisioning migrated a tenant as the provisioner
// role, so every table belonged to it; the tenant role, which runs every later
// migration, could not alter any of them ("must be owner of table", 42501).
// Run with real roles: the provisioner creates the tenant role and the tables,
// hands them over, and the tenant role can then ALTER one.
func TestTransferTenantOwnershipLetsTheTenantAlterItsTables(t *testing.T) {
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	admin, err := sql.Open(pgDriverName, base)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close() })

	suffix := strings.ReplaceAll(uuid.NewString()[:8], "-", "")
	prov, tenant, dbName := "prov_"+suffix, "tenant_"+suffix, "own_"+suffix
	q := quoteIdentifier
	for _, stmt := range []string{
		`CREATE ROLE ` + q(prov) + ` LOGIN CREATEDB CREATEROLE PASSWORD 'pw'`,
		`CREATE DATABASE ` + q(dbName) + ` OWNER ` + q(prov),
	} {
		if _, err := admin.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		_, _ = admin.ExecContext(ctx, `DROP DATABASE IF EXISTS `+q(dbName)+` WITH (FORCE)`)
		_, _ = admin.ExecContext(ctx, `DROP ROLE IF EXISTS `+q(tenant))
		_, _ = admin.ExecContext(ctx, `DROP ROLE IF EXISTS `+q(prov))
	})

	as := func(user, pass string) *sql.DB {
		u, _ := url.Parse(base)
		u.User = url.UserPassword(user, pass)
		u.Path = "/" + dbName
		db, err := sql.Open(pgDriverName, u.String())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = db.Close() })
		return db
	}
	p := as(prov, "pw")
	for _, stmt := range []string{
		`CREATE TABLE maintenance_run_nodes (id bigserial PRIMARY KEY)`,
		`CREATE ROLE ` + q(tenant) + ` LOGIN NOINHERIT PASSWORD 'tw'`,
		`GRANT ALL ON ALL TABLES IN SCHEMA public TO ` + q(tenant),
		`GRANT CREATE, USAGE ON SCHEMA public TO ` + q(tenant),
	} {
		if _, err := p.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	tdb := as(tenant, "tw")
	const alter = `ALTER TABLE maintenance_run_nodes ADD COLUMN step varchar(16) NOT NULL DEFAULT ''`
	if _, err := tdb.ExecContext(ctx, alter); err == nil {
		t.Fatal("precondition: the tenant could alter a table it does not own")
	}

	if err := TransferTenantOwnership(ctx, p, tenant); err != nil {
		t.Fatalf("transfer: %v", err)
	}
	if _, err := tdb.ExecContext(ctx, alter); err != nil {
		t.Fatalf("the tenant still cannot alter its table: %v", err)
	}
	// Idempotent: nothing left to move.
	if err := TransferTenantOwnership(ctx, p, tenant); err != nil {
		t.Fatalf("second run: %v", err)
	}
}

// A connection that owns nothing reports every object it could not move, and
// who owns it — the line an operator needs in the migrate log.
func TestTransferTenantOwnershipNamesWhatItCouldNotMove(t *testing.T) {
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	admin, err := sql.Open(pgDriverName, base)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	suffix := strings.ReplaceAll(uuid.NewString()[:8], "-", "")
	other, tenant, table, dbName := "other_"+suffix, "tenant_"+suffix, "tbl_"+suffix, "own_"+suffix
	q := quoteIdentifier
	for _, stmt := range []string{
		`CREATE ROLE ` + q(other) + ` LOGIN PASSWORD 'ow'`,
		`CREATE ROLE ` + q(tenant),
		`CREATE DATABASE ` + q(dbName),
	} {
		if _, err := admin.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		_, _ = admin.ExecContext(ctx, `DROP DATABASE IF EXISTS `+q(dbName)+` WITH (FORCE)`)
		_, _ = admin.ExecContext(ctx, `DROP ROLE IF EXISTS `+q(other))
		_, _ = admin.ExecContext(ctx, `DROP ROLE IF EXISTS `+q(tenant))
	})
	// The table, owned by the superuser, in a database of its own: never in
	// the shared test database's public schema.
	su, _ := url.Parse(base)
	su.Path = "/" + dbName
	owner, err := sql.Open(pgDriverName, su.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = owner.Close() })
	if _, err := owner.ExecContext(ctx, `CREATE TABLE `+q(table)+` (id int)`); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(base)
	u.Path = "/" + dbName
	u.User = url.UserPassword(other, "ow")
	o, err := sql.Open(pgDriverName, u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer o.Close()
	err = TransferTenantOwnership(ctx, o, tenant)
	if err == nil || !strings.Contains(err.Error(), table+" (owned by ") {
		t.Fatalf("error does not name the object and its owner: %v", err)
	}
}
