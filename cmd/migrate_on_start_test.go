package cmd

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/glueops/apiary/internal/config"
)

func TestTenantMigrationErrorNamesEveryFailedTenant(t *testing.T) {
	err := &tenantMigrationError{failed: []string{"a", "b"}, total: 5}
	if msg := err.Error(); !strings.Contains(msg, "2 of 5") || !strings.Contains(msg, "a, b") {
		t.Fatalf("message %q does not say which tenants failed", msg)
	}
}

func TestLatestTenantVersionReadsTheEmbeddedMigrations(t *testing.T) {
	v, err := latestTenantVersion()
	if err != nil || v <= 0 {
		t.Fatalf("latest tenant version = %d, %v", v, err)
	}
}

// Two processes starting at once (the api and the worker on one deploy) must
// both come up, and the schema must be migrated once rather than raced: goose
// run twice concurrently against an empty database collides on its own
// version table.
func TestMigrateOnStartIsSafeToRunConcurrently(t *testing.T) {
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	admin, err := sql.Open(pgDriverName, base)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("mos_%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_, _ = admin.Exec("DROP DATABASE IF EXISTS " + name + " WITH (FORCE)")
		_ = admin.Close()
	})
	if _, err := admin.Exec("CREATE DATABASE " + name); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(base)
	u.Path = "/" + name
	cfg := &config.Config{DatabaseURL: u.String(), MigrateOnStart: true}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = migrateOnStart(context.Background(), cfg)
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("process %d: %v", i, err)
		}
	}

	db, err := sql.Open(pgDriverName, cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var n int
	if err := db.QueryRow("SELECT count(*) FROM river_job").Scan(&n); err != nil {
		t.Fatalf("River was not migrated: %v", err)
	}
	if err := db.QueryRow("SELECT count(*) FROM organizations").Scan(&n); err != nil {
		t.Fatalf("control was not migrated: %v", err)
	}
}

func TestMigrateOnStartDoesNothingWhenOff(t *testing.T) {
	// An unreachable DSN proves nothing is dialled.
	cfg := &config.Config{DatabaseURL: "postgres://nobody@127.0.0.1:1/none", MigrateOnStart: false}
	if err := migrateOnStart(context.Background(), cfg); err != nil {
		t.Fatalf("off, it still did something: %v", err)
	}
}
