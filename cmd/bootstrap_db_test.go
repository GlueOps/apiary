package cmd

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/glueops/apiary/internal/database"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestBootstrapDBCreatesSeparatedRolesAndHandsOverTheDatabase(t *testing.T) {
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	admin, err := sql.Open(pgDriverName, base)
	if err != nil {
		t.Fatal(err)
	}
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	name, app, prov := "boot_"+suffix, "boot_app_"+suffix, "boot_prov_"+suffix
	t.Cleanup(func() {
		_, _ = admin.Exec("DROP DATABASE IF EXISTS " + name + " WITH (FORCE)")
		_, _ = admin.Exec("DROP ROLE IF EXISTS " + app)
		_, _ = admin.Exec("DROP ROLE IF EXISTS " + prov)
		_ = admin.Close()
	})
	if _, err := admin.Exec("CREATE DATABASE " + name); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(base)
	u.Path = "/" + name
	adminURL := u.String()

	// Something the superuser already created — the `permission denied for
	// table` case from the first deploy.
	pre, err := sql.Open(pgDriverName, adminURL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pre.Exec("CREATE TABLE early (id serial PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	_ = pre.Close()

	var out bytes.Buffer
	plan := bootstrapPlan{AdminURL: adminURL, AppRole: app, ProvisionerRole: prov}
	if err := bootstrapDB(context.Background(), &out, plan); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}

	appDSN := regexp.MustCompile(`(?m)^DATABASE_URL=(\S+)$`).FindStringSubmatch(out.String())
	provDSN := regexp.MustCompile(`(?m)^PROVISIONER_DATABASE_URL=(\S+)$`).FindStringSubmatch(out.String())
	if appDSN == nil || provDSN == nil {
		t.Fatalf("no DSNs printed:\n%s", out.String())
	}

	// The app DSN works, passes the F6 guard, and owns what was there.
	appDB, err := database.OpenControlDB(appDSN[1])
	if err != nil {
		t.Fatal(err)
	}
	sqlApp, _ := appDB.DB()
	defer func() { _ = sqlApp.Close() }()
	if err := database.AssertNoDatabaseAdminRights(context.Background(), appDB); err != nil {
		t.Fatalf("the app role fails the F6 guard: %v", err)
	}
	if _, err := sqlApp.Exec("ALTER TABLE early ADD COLUMN x int"); err != nil {
		t.Fatalf("the app role cannot migrate a table that was there before: %v", err)
	}
	if _, err := sqlApp.Exec("CREATE TABLE later (id int)"); err != nil {
		t.Fatalf("the app role cannot create tables: %v", err)
	}

	var createDB, createRole, super bool
	provDB, err := sql.Open(pgDriverName, provDSN[1])
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = provDB.Close() }()
	if err := provDB.QueryRow("SELECT rolsuper, rolcreatedb, rolcreaterole FROM pg_roles WHERE rolname = current_user").
		Scan(&super, &createDB, &createRole); err != nil {
		t.Fatalf("the provisioner DSN does not connect: %v", err)
	}
	if super || !createDB || !createRole {
		t.Fatalf("provisioner super=%v createdb=%v createrole=%v, want false/true/true", super, createDB, createRole)
	}

	// Idempotent, and an existing role keeps its password unless rotated.
	out.Reset()
	if err := bootstrapDB(context.Background(), &out, plan); err != nil {
		t.Fatalf("second run: %v", err)
	}
	if !strings.Contains(out.String(), ":<unchanged>@") {
		t.Fatalf("second run printed new passwords without --rotate:\n%s", out.String())
	}
	if err := sqlApp.Ping(); err != nil {
		t.Fatalf("the second run broke the app's credential: %v", err)
	}
}

func TestBootstrapDBRefusesUnsafePlans(t *testing.T) {
	for name, p := range map[string]bootstrapPlan{
		"same role":     {AdminURL: "postgres://u@h/db", AppRole: "a", ProvisionerRole: "a"},
		"bad role name": {AdminURL: "postgres://u@h/db", AppRole: "a; drop", ProvisionerRole: "b"},
		"no database":   {AdminURL: "postgres://u@h", AppRole: "a", ProvisionerRole: "b"},
	} {
		t.Run(name, func(t *testing.T) {
			if err := bootstrapDB(context.Background(), &bytes.Buffer{}, p); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}

func TestSchemaHintNamesTheFix(t *testing.T) {
	if h := schemaHint(&pgconn.PgError{Code: "42P01"}); !strings.Contains(h, "MIGRATE_ON_START") {
		t.Fatalf("undefined table hint = %q", h)
	}
	if h := schemaHint(fmt.Errorf("wrapped: %w", &pgconn.PgError{Code: "42501"})); !strings.Contains(h, "bootstrap-db") {
		t.Fatalf("permission hint = %q", h)
	}
	if h := schemaHint(errors.New("other")); h != "" {
		t.Fatalf("unrelated error got a hint: %q", h)
	}
}
