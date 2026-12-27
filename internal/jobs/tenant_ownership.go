package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// TransferTenantOwnership makes `role` the owner of every table and sequence in
// the connected database's public schema that it does not already own.
//
// OWNERSHIP, NOT PRIVILEGES. Tenant migrations run as the tenant role, and
// Postgres requires ownership for DDL: a role holding ALL PRIVILEGES on a table
// still fails to add a column to it with "must be owner of table" (42501).
// Provisioning used to run a tenant's first migrations as the provisioner role
// and stop at grants, so every table belonged to the provisioner and the first
// migration after provisioning that altered a table failed for that tenant.
//
// The connection must be able to give the objects away: their owner (the
// provisioner, for tables it migrated) or a superuser. Giving an object to a
// role also requires being able to act as that role, so this first grants the
// connecting role membership in it — permitted for the role that created it,
// which holds ADMIN OPTION on it. A failure of that grant is not returned: a
// superuser does not need it, and if it mattered, the ALTERs fail with a
// clearer error.
//
// Every object is attempted; the error names each one that could not be moved
// and who owns it, so an operator reading the log knows exactly what to fix.
func TransferTenantOwnership(ctx context.Context, db *sql.DB, role string) error {
	_, _ = db.ExecContext(ctx, `GRANT `+quoteIdentifier(role)+` TO CURRENT_USER`)

	// Statements built by Postgres with format('%I'), the role as a bind
	// parameter, so nothing is concatenated here. The ::text cast is required:
	// format() is variadic over "any" and cannot infer $1's type.
	rows, err := db.QueryContext(ctx, `
		SELECT format('ALTER TABLE public.%I OWNER TO %I', tablename, $1::text), tablename, tableowner::text
		FROM pg_tables WHERE schemaname = 'public' AND tableowner <> $1::text
		UNION ALL
		SELECT format('ALTER SEQUENCE public.%I OWNER TO %I', sequencename, $1::text), sequencename, sequenceowner::text
		FROM pg_sequences WHERE schemaname = 'public' AND sequenceowner <> $1::text`, role)
	if err != nil {
		return fmt.Errorf("list objects not owned by %s: %w", role, err)
	}
	type obj struct{ stmt, name, owner string }
	var objs []obj
	for rows.Next() {
		var o obj
		if err := rows.Scan(&o.stmt, &o.name, &o.owner); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan objects: %w", err)
		}
		objs = append(objs, o)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return fmt.Errorf("list objects not owned by %s: %w", role, err)
	}

	var failed []string
	var first error
	for _, o := range objs {
		if _, err := db.ExecContext(ctx, o.stmt); err != nil {
			failed = append(failed, o.name+" (owned by "+o.owner+")")
			if first == nil {
				first = err
			}
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("could not give %d object(s) to %s: %s: %w",
			len(failed), role, strings.Join(failed, ", "), first)
	}
	return nil
}
