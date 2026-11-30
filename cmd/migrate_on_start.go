package cmd

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/glueops/apiary/internal/config"
	"github.com/glueops/apiary/internal/migrations"
	"github.com/pressly/goose/v3"
)

// migrateLockKey is the advisory lock that serialises migrate-on-start. Any
// fixed value works; it only has to be the same in every process.
const migrateLockKey int64 = 0x61706961727900 // "apiary\0"

// migrateOnStart brings every schema up to date before a process starts work,
// when MIGRATE_ON_START is set.
//
// Serialised by a session advisory lock on the control database, so an api and
// a worker started together (or several replicas) migrate once: the second
// waits, then finds nothing to do.
//
// A control or River failure stops startup — nothing can run against a control
// schema it does not match. A TENANT failure does not: one broken tenant
// database must not take the platform down for every other organisation. It is
// logged at ERROR, naming the tenant, which is the signal that was missing when
// a tenant sat on an old schema for hours and its maintenance window started
// three hours late.
func migrateOnStart(ctx context.Context, cfg *config.Config) error {
	if !cfg.MigrateOnStart {
		return nil
	}
	db, err := sql.Open(pgDriverName, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("migrate on start: %w", err)
	}
	defer func() { _ = db.Close() }()
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("migrate on start: connect: %w", err)
	}
	defer func() { _ = conn.Close() }()

	var got bool
	if err := conn.QueryRowContext(ctx, "SELECT pg_try_advisory_lock($1)", migrateLockKey).Scan(&got); err != nil {
		return fmt.Errorf("migrate on start: lock: %w", err)
	}
	if !got {
		slog.InfoContext(ctx, "another process is migrating; waiting for it")
		if _, err := conn.ExecContext(ctx, "SELECT pg_advisory_lock($1)", migrateLockKey); err != nil {
			return fmt.Errorf("migrate on start: lock: %w", err)
		}
	}
	defer func() {
		_, _ = conn.ExecContext(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock($1)", migrateLockKey)
	}()

	slog.InfoContext(ctx, "MIGRATE_ON_START: migrating control, River and tenant databases")
	migrateDBUrl, migrateScope, migrateOrg, migrateSteps, migrateRiver = cfg.DatabaseURL, "all", "", 0, true
	err = runMigrations(ctx, gooseAction{kind: "up"})
	var tenantErr *tenantMigrationError
	if errors.As(err, &tenantErr) {
		slog.ErrorContext(ctx, "starting anyway: tenants that did not migrate will fail whatever "+
			"touches their new tables until `apiary migrate` succeeds for them", "error", err)
		return nil
	}
	if err != nil {
		return fmt.Errorf("migrate on start: %w", err)
	}
	slog.InfoContext(ctx, "MIGRATE_ON_START: done")
	return nil
}

// warnTenantsBehind logs, at ERROR, every tenant database whose schema is older
// than this binary's migrations. Run at worker startup when MIGRATE_ON_START is
// off, because the worker's ticks are what fail — quietly, once a minute — on a
// tenant that is behind.
//
// Best effort throughout: a tenant that cannot be checked is logged and
// skipped, and nothing here stops the worker.
func warnTenantsBehind(ctx context.Context, cfg *config.Config) {
	latest, err := latestTenantVersion()
	if err != nil {
		slog.WarnContext(ctx, "could not read this binary's tenant migrations", "error", err)
		return
	}
	controlSQL, err := sql.Open(pgDriverName, cfg.DatabaseURL)
	if err != nil {
		return
	}
	defer func() { _ = controlSQL.Close() }()

	for _, org := range fetchOrgsBestEffort(controlSQL, "") {
		if org.ConnectionString == "" {
			continue
		}
		dsn, err := decryptOrgDSN(org)
		if err != nil {
			continue
		}
		have, err := tenantVersion(ctx, dsn)
		if err != nil {
			slog.WarnContext(ctx, "could not read a tenant's schema version",
				"organization_id", org.ID, "error", err)
			continue
		}
		if have < latest {
			slog.ErrorContext(ctx, "tenant database is behind this release's migrations; its scheduled "+
				"work (maintenance windows, capacity sync, onboarding) will fail until it is migrated. "+
				"Run `apiary migrate`, or set MIGRATE_ON_START=true",
				"organization_id", org.ID, "organization", org.Name,
				"schema_version", have, "expected_version", latest)
		}
	}
}

func latestTenantVersion() (int64, error) {
	goose.SetBaseFS(migrations.TenantFS)
	ms, err := goose.CollectMigrations("tenant", 0, goose.MaxVersion)
	if err != nil {
		return 0, err
	}
	last, err := ms.Last()
	if err != nil {
		return 0, err
	}
	return last.Version, nil
}

func tenantVersion(ctx context.Context, dsn string) (int64, error) {
	db, err := sql.Open(pgDriverName, dsn)
	if err != nil {
		return 0, err
	}
	defer func() { _ = db.Close() }()
	var v int64
	err = db.QueryRowContext(ctx,
		"SELECT coalesce(max(version_id), 0) FROM goose_db_version WHERE is_applied").Scan(&v)
	return v, err
}
