-- +goose Up
-- modify "maintenance_run_nodes" table
ALTER TABLE "maintenance_run_nodes" ADD COLUMN "step" character varying(16) NOT NULL DEFAULT '';

-- +goose Down
-- reverse: modify "maintenance_run_nodes" table
ALTER TABLE "maintenance_run_nodes" DROP COLUMN "step";
