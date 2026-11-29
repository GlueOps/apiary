-- +goose Up
-- modify "maintenance_run_nodes" table
ALTER TABLE "maintenance_run_nodes" ADD COLUMN "migrations" jsonb NOT NULL DEFAULT '[]';
-- modify "maintenance_runs" table
ALTER TABLE "maintenance_runs" ADD CONSTRAINT "ck_maintenance_drain_bwlimit" CHECK ((drain_bwlimit_mib >= 0) AND (drain_bwlimit_mib <= 100000)), ADD CONSTRAINT "ck_maintenance_drain_mode" CHECK ((drain_mode)::text = ANY ((ARRAY[''::character varying, 'return-home'::character varying, 'one-way'::character varying])::text[])), ADD COLUMN "drain_mode" character varying(16) NOT NULL DEFAULT '', ADD COLUMN "drain_targets" jsonb NOT NULL DEFAULT '[]', ADD COLUMN "drain_bwlimit_mib" bigint NOT NULL DEFAULT 0, ADD COLUMN "migration_network" character varying(64) NOT NULL DEFAULT '';
-- modify "maintenance_schedules" table
ALTER TABLE "maintenance_schedules" ADD CONSTRAINT "ck_maintenance_drain_bwlimit" CHECK ((drain_bwlimit_mib >= 0) AND (drain_bwlimit_mib <= 100000)), ADD CONSTRAINT "ck_maintenance_drain_mode" CHECK ((drain_mode)::text = ANY ((ARRAY[''::character varying, 'return-home'::character varying, 'one-way'::character varying])::text[])), ADD COLUMN "drain_mode" character varying(16) NOT NULL DEFAULT '', ADD COLUMN "drain_targets" jsonb NOT NULL DEFAULT '[]', ADD COLUMN "drain_bwlimit_mib" bigint NOT NULL DEFAULT 0, ADD COLUMN "migration_network" character varying(64) NOT NULL DEFAULT '';

-- +goose Down
-- Constraints before columns: dropping a column drops its check constraint too, so
-- the order Atlas generated (columns first) fails on the DROP CONSTRAINT.
-- reverse: modify "maintenance_schedules" table
ALTER TABLE "maintenance_schedules" DROP CONSTRAINT "ck_maintenance_drain_mode", DROP CONSTRAINT "ck_maintenance_drain_bwlimit", DROP COLUMN "migration_network", DROP COLUMN "drain_bwlimit_mib", DROP COLUMN "drain_targets", DROP COLUMN "drain_mode";
-- reverse: modify "maintenance_runs" table
ALTER TABLE "maintenance_runs" DROP CONSTRAINT "ck_maintenance_drain_mode", DROP CONSTRAINT "ck_maintenance_drain_bwlimit", DROP COLUMN "migration_network", DROP COLUMN "drain_bwlimit_mib", DROP COLUMN "drain_targets", DROP COLUMN "drain_mode";
-- reverse: modify "maintenance_run_nodes" table
ALTER TABLE "maintenance_run_nodes" DROP COLUMN "migrations";
