-- +goose Up
-- modify "dhcp_servers" table
ALTER TABLE "dhcp_servers" ADD COLUMN "applied_digest" character varying(71) NOT NULL DEFAULT '', ADD COLUMN "status" character varying(32) NOT NULL DEFAULT '', ADD COLUMN "status_detail" character varying(500) NOT NULL DEFAULT '', ADD COLUMN "status_at" timestamptz NULL;
-- modify "ip_networks" table
ALTER TABLE "ip_networks" ADD COLUMN "leases_reported_at" timestamptz NULL;
-- create "dhcp_leases" table
CREATE TABLE "dhcp_leases" (
  "ip" character varying(15) NOT NULL,
  "network_id" uuid NOT NULL,
  "block_id" uuid NOT NULL,
  "mac" character varying(17) NOT NULL,
  "client_id" character varying(510) NOT NULL,
  "duid" character varying(260) NOT NULL,
  "hostname" character varying(253) NOT NULL,
  "state" character varying(16) NOT NULL,
  "expires_at" timestamptz NULL,
  PRIMARY KEY ("ip"),
  CONSTRAINT "fk_ip_blocks_leases" FOREIGN KEY ("block_id") REFERENCES "ip_blocks" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "ck_dhcp_leases_state" CHECK ((state)::text = ANY ((ARRAY['assigned'::character varying, 'declined'::character varying])::text[]))
);
-- create index "idx_dhcp_leases_block_id" to table: "dhcp_leases"
CREATE INDEX "idx_dhcp_leases_block_id" ON "dhcp_leases" ("block_id");
-- create index "idx_dhcp_leases_network_id" to table: "dhcp_leases"
CREATE INDEX "idx_dhcp_leases_network_id" ON "dhcp_leases" ("network_id");

-- +goose Down
-- reverse: create index "idx_dhcp_leases_network_id" to table: "dhcp_leases"
DROP INDEX "idx_dhcp_leases_network_id";
-- reverse: create index "idx_dhcp_leases_block_id" to table: "dhcp_leases"
DROP INDEX "idx_dhcp_leases_block_id";
-- reverse: create "dhcp_leases" table
DROP TABLE "dhcp_leases";
-- reverse: modify "ip_networks" table
ALTER TABLE "ip_networks" DROP COLUMN "leases_reported_at";
-- reverse: modify "dhcp_servers" table
ALTER TABLE "dhcp_servers" DROP COLUMN "status_at", DROP COLUMN "status_detail", DROP COLUMN "status", DROP COLUMN "applied_digest";
