-- +goose Up
-- modify "bees" table
ALTER TABLE "bees" ADD COLUMN "observed_node" character varying(255) NOT NULL DEFAULT '', ADD COLUMN "observed_addresses" jsonb NOT NULL DEFAULT '[]';

-- +goose Down
-- reverse: modify "bees" table
ALTER TABLE "bees" DROP COLUMN "observed_addresses", DROP COLUMN "observed_node";
