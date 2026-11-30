-- +goose Up
-- modify "hypervisors" table
ALTER TABLE "hypervisors" ADD COLUMN "maintenance_hold_at" timestamptz NULL, ADD COLUMN "maintenance_hold_reason" text NOT NULL DEFAULT '', ADD COLUMN "maintenance_hold_by_id" uuid NULL;

-- +goose Down
-- reverse: modify "hypervisors" table
ALTER TABLE "hypervisors" DROP COLUMN "maintenance_hold_by_id", DROP COLUMN "maintenance_hold_reason", DROP COLUMN "maintenance_hold_at";
