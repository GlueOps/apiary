package cmd

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/spf13/cobra"
)

var (
	bootstrapAdminURL        string
	bootstrapAppRole         string
	bootstrapProvisionerRole string
	bootstrapRotate          bool
)

var bootstrapDBCmd = &cobra.Command{
	Use:   "bootstrap-db",
	Short: "Create the app and provisioner roles and hand the control database to the app role",
	Long: "Run once against a fresh Postgres, as its superuser, connected to the database APIary will\n" +
		"use. It replaces the manual first-deploy steps:\n\n" +
		"  - creates the app role (no SUPERUSER/CREATEDB/CREATEROLE) for DATABASE_URL\n" +
		"  - creates the provisioner role (CREATEDB + CREATEROLE only) for PROVISIONER_DATABASE_URL\n" +
		"  - makes the app role owner of the database, its public schema, and every object already\n" +
		"    in it, so the app can run its own migrations (MIGRATE_ON_START)\n" +
		"  - prints both DSNs\n\n" +
		"Idempotent. Re-running enforces the roles' attributes and ownership again; passwords are only\n" +
		"set for roles it creates, or for both with --rotate. Only the control database is touched:\n" +
		"tenant databases belong to the provisioner and their own roles.",
	RunE: func(cmd *cobra.Command, _ []string) error {
		if bootstrapAdminURL == "" {
			return errors.New("--admin-url is required: a superuser DSN for the database APIary will use")
		}
		return bootstrapDB(cmd.Context(), cmd.OutOrStdout(), bootstrapPlan{
			AdminURL:        bootstrapAdminURL,
			AppRole:         bootstrapAppRole,
			ProvisionerRole: bootstrapProvisionerRole,
			Rotate:          bootstrapRotate,
		})
	},
}

func init() {
	rootCmd.AddCommand(bootstrapDBCmd)
	f := bootstrapDBCmd.Flags()
	f.StringVar(&bootstrapAdminURL, "admin-url", "", "Superuser DSN, connected to the database APIary will use")
	f.StringVar(&bootstrapAppRole, "app-role", "apiary_app", "Role for DATABASE_URL")
	f.StringVar(&bootstrapProvisionerRole, "provisioner-role", "apiary_provisioner", "Role for PROVISIONER_DATABASE_URL")
	f.BoolVar(&bootstrapRotate, "rotate", false, "Set new passwords for both roles even if they exist")
}

type bootstrapPlan struct {
	AdminURL        string
	AppRole         string
	ProvisionerRole string
	Rotate          bool
}

var roleNameRE = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

// reownPublic gives every object in the public schema to the app role.
//
// Not REASSIGN OWNED: the bootstrap superuser owns system objects, and the
// provisioner owns every tenant database, so reassigning either role's objects
// takes far more than this database. A table's owned and identity sequences
// follow the table, so only free-standing sequences are altered directly.
const reownPublic = `DO $$
DECLARE r record; app text := %L;
BEGIN
  FOR r IN
    SELECT c.oid::regclass AS obj,
           CASE c.relkind WHEN 'v' THEN 'VIEW' WHEN 'm' THEN 'MATERIALIZED VIEW'
                          WHEN 'S' THEN 'SEQUENCE' ELSE 'TABLE' END AS kind
    FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE n.nspname = 'public' AND c.relkind IN ('r','p','v','m','S')
      AND c.relowner <> app::regrole
      AND NOT (c.relkind = 'S' AND EXISTS (
            SELECT 1 FROM pg_depend d WHERE d.objid = c.oid AND d.deptype IN ('a','i')))
  LOOP EXECUTE format('ALTER %%s %%s OWNER TO %%I', r.kind, r.obj, app); END LOOP;
  FOR r IN SELECT p.oid::regprocedure AS obj FROM pg_proc p
           JOIN pg_namespace n ON n.oid = p.pronamespace
           WHERE n.nspname = 'public' AND p.proowner <> app::regrole
  LOOP EXECUTE format('ALTER ROUTINE %%s OWNER TO %%I', r.obj, app); END LOOP;
  FOR r IN SELECT t.oid::regtype AS obj FROM pg_type t
           JOIN pg_namespace n ON n.oid = t.typnamespace
           WHERE n.nspname = 'public' AND t.typtype IN ('e','d') AND t.typowner <> app::regrole
  LOOP EXECUTE format('ALTER TYPE %%s OWNER TO %%I', r.obj, app); END LOOP;
END $$`

func bootstrapDB(ctx context.Context, out io.Writer, p bootstrapPlan) error {
	for _, r := range []string{p.AppRole, p.ProvisionerRole} {
		if !roleNameRE.MatchString(r) {
			return fmt.Errorf("role name %q: use lowercase letters, digits and _", r)
		}
	}
	if p.AppRole == p.ProvisionerRole {
		return errors.New("the app and provisioner roles must differ: that separation is the point")
	}
	admin, err := url.Parse(p.AdminURL)
	if err != nil || admin.Host == "" || len(admin.Path) < 2 {
		return errors.New("--admin-url must be a postgres:// DSN naming a host and a database")
	}

	db, err := sql.Open(pgDriverName, p.AdminURL)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	var super bool
	if err := db.QueryRowContext(ctx,
		"SELECT rolsuper FROM pg_roles WHERE rolname = current_user").Scan(&super); err != nil {
		return fmt.Errorf("connect with --admin-url: %w", err)
	}
	if !super {
		return errors.New("--admin-url must be a superuser: only a superuser can create a role " +
			"with CREATEROLE and hand it a database")
	}

	// exec runs a statement built by format() server-side, so identifiers and
	// literals are quoted by Postgres rather than by string concatenation.
	exec := func(tmpl string, args ...any) error {
		var stmt string
		if err := db.QueryRowContext(ctx, "SELECT format("+quoteLiteral(tmpl)+
			placeholders(len(args))+")", args...).Scan(&stmt); err != nil {
			return err
		}
		_, err := db.ExecContext(ctx, stmt)
		return err
	}

	passwords := map[string]string{}
	for _, role := range []struct{ name, attrs string }{
		{p.AppRole, "LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE"},
		{p.ProvisionerRole, "LOGIN NOSUPERUSER CREATEDB CREATEROLE"},
	} {
		var exists bool
		if err := db.QueryRowContext(ctx,
			"SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = $1)", role.name).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			if err := exec("CREATE ROLE %I "+role.attrs, role.name); err != nil {
				return fmt.Errorf("create role %s: %w", role.name, err)
			}
		} else if err := exec("ALTER ROLE %I "+role.attrs, role.name); err != nil {
			return fmt.Errorf("enforce attributes on %s: %w", role.name, err)
		}
		if !exists || p.Rotate {
			pw, err := randomPassword()
			if err != nil {
				return err
			}
			if err := exec("ALTER ROLE %I PASSWORD %L", role.name, pw); err != nil {
				return fmt.Errorf("set password for %s: %w", role.name, err)
			}
			passwords[role.name] = pw
		}
	}

	var dbName string
	if err := db.QueryRowContext(ctx, "SELECT current_database()").Scan(&dbName); err != nil {
		return err
	}
	if err := exec("ALTER DATABASE %I OWNER TO %I", dbName, p.AppRole); err != nil {
		return fmt.Errorf("hand the database to %s: %w", p.AppRole, err)
	}
	if err := exec("ALTER SCHEMA public OWNER TO %I", p.AppRole); err != nil {
		return fmt.Errorf("hand the public schema to %s: %w", p.AppRole, err)
	}
	if err := exec(reownPublic, p.AppRole); err != nil {
		return fmt.Errorf("hand existing objects to %s: %w", p.AppRole, err)
	}
	// The provisioner only needs to connect here; it creates tenant databases.
	if err := exec("GRANT CONNECT ON DATABASE %I TO %I", dbName, p.ProvisionerRole); err != nil {
		return fmt.Errorf("grant connect to %s: %w", p.ProvisionerRole, err)
	}

	_, _ = fmt.Fprintf(out, "Database %q is owned by %s; %s can create tenants.\n\n", dbName, p.AppRole, p.ProvisionerRole)
	_, _ = fmt.Fprintln(out, "Store these as secrets (api + worker: DATABASE_URL; worker: PROVISIONER_DATABASE_URL):")
	_, _ = fmt.Fprintln(out)
	_, _ = fmt.Fprintf(out, "DATABASE_URL=%s\n", dsnFor(admin, p.AppRole, passwords[p.AppRole]))
	_, _ = fmt.Fprintf(out, "PROVISIONER_DATABASE_URL=%s\n", dsnFor(admin, p.ProvisionerRole, passwords[p.ProvisionerRole]))
	if len(passwords) < 2 {
		_, _ = fmt.Fprintln(out, "\nA role that already existed kept its password (shown as <unchanged>); "+
			"pass --rotate to set new ones.")
	}
	_, _ = fmt.Fprintln(out, "\nThen set MIGRATE_ON_START=true, or run `apiary migrate` with DATABASE_URL.")
	return nil
}

func dsnFor(admin *url.URL, role, password string) string {
	u := *admin
	if password == "" {
		// Not url.UserPassword: it would escape the brackets into noise.
		u.User = url.User(role)
		s := u.String()
		return s[:len(u.Scheme)+3+len(role)] + ":<unchanged>" + s[len(u.Scheme)+3+len(role):]
	}
	u.User = url.UserPassword(role, password)
	return u.String()
}

func randomPassword() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func quoteLiteral(s string) string {
	out := []byte{'\''}
	for i := 0; i < len(s); i++ {
		if s[i] == '\'' {
			out = append(out, '\'')
		}
		out = append(out, s[i])
	}
	return string(append(out, '\''))
}

func placeholders(n int) string {
	s := ""
	for i := 1; i <= n; i++ {
		s += fmt.Sprintf(", $%d::text", i)
	}
	return s
}

// schemaHint turns the two errors a first deploy hits on its first query into
// the step that fixes them. Empty for anything else.
func schemaHint(err error) string {
	var pg *pgconn.PgError
	if !errors.As(err, &pg) {
		return ""
	}
	switch pg.Code {
	case "42P01": // undefined_table
		return " — the control schema has not been migrated: set MIGRATE_ON_START=true, " +
			"or run `apiary migrate` with this DATABASE_URL"
	case "42501": // insufficient_privilege
		return " — the table belongs to a different role than DATABASE_URL's (usually because " +
			"migrations ran as the superuser): `apiary bootstrap-db --admin-url <superuser DSN>` " +
			"hands every object to the app role"
	}
	return ""
}
