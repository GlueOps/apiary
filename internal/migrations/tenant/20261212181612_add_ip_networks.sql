-- +goose Up
-- create "ip_networks" table
CREATE TABLE "ip_networks" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "name" character varying(100) NOT NULL,
  "description" text NOT NULL,
  "isolated" boolean NOT NULL,
  "mac_prefix" character varying(8) NOT NULL,
  "last_kea_id" bigint NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id")
);
-- create index "ux_ip_networks_name" to table: "ip_networks"
CREATE UNIQUE INDEX "ux_ip_networks_name" ON "ip_networks" ("name");
-- create "ip_blocks" table
CREATE TABLE "ip_blocks" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "network_id" uuid NOT NULL,
  "cidr" character varying(18) NOT NULL,
  "gateway" character varying(15) NOT NULL,
  "description" text NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_ip_networks_blocks" FOREIGN KEY ("network_id") REFERENCES "ip_networks" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- create index "idx_ip_blocks_network_id" to table: "ip_blocks"
CREATE INDEX "idx_ip_blocks_network_id" ON "ip_blocks" ("network_id");
-- create index "ux_ip_blocks_cidr" to table: "ip_blocks"
CREATE UNIQUE INDEX "ux_ip_blocks_cidr" ON "ip_blocks" ("cidr");
-- create "dhcp_subnets" table
CREATE TABLE "dhcp_subnets" (
  "block_id" uuid NOT NULL,
  "kea_id" bigint NOT NULL,
  "dns_servers" jsonb NOT NULL,
  "lease_seconds" bigint NOT NULL,
  PRIMARY KEY ("block_id"),
  CONSTRAINT "fk_ip_blocks_dhcp" FOREIGN KEY ("block_id") REFERENCES "ip_blocks" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- create "dhcp_pools" table
CREATE TABLE "dhcp_pools" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "block_id" uuid NOT NULL,
  "first" character varying(15) NOT NULL,
  "last" character varying(15) NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_dhcp_subnets_pools" FOREIGN KEY ("block_id") REFERENCES "dhcp_subnets" ("block_id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- create index "idx_dhcp_pools_block_id" to table: "dhcp_pools"
CREATE INDEX "idx_dhcp_pools_block_id" ON "dhcp_pools" ("block_id");
-- create "dhcp_servers" table
CREATE TABLE "dhcp_servers" (
  "hypervisor_id" uuid NOT NULL,
  "network_id" uuid NOT NULL,
  "role" character varying(8) NOT NULL,
  "ha_address" character varying(15) NOT NULL,
  "bridge" character varying(15) NOT NULL,
  "server_identifier" character varying(15) NOT NULL,
  "next_server" character varying(15) NOT NULL,
  PRIMARY KEY ("hypervisor_id"),
  CONSTRAINT "fk_dhcp_servers_hypervisor" FOREIGN KEY ("hypervisor_id") REFERENCES "hypervisors" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "fk_ip_networks_dhcp_servers" FOREIGN KEY ("network_id") REFERENCES "ip_networks" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "ck_dhcp_servers_role" CHECK ((role)::text = ANY ((ARRAY['primary'::character varying, 'standby'::character varying])::text[]))
);
-- create index "ux_dhcp_servers_role" to table: "dhcp_servers"
CREATE UNIQUE INDEX "ux_dhcp_servers_role" ON "dhcp_servers" ("network_id", "role");
-- create "dhcp_services" table
CREATE TABLE "dhcp_services" (
  "network_id" uuid NOT NULL,
  "bridge" character varying(15) NOT NULL,
  "mac_filter" boolean NOT NULL,
  "server_identifier" character varying(15) NOT NULL,
  "next_server" character varying(15) NOT NULL,
  "boot_file" character varying(128) NOT NULL,
  PRIMARY KEY ("network_id"),
  CONSTRAINT "fk_ip_networks_dhcp" FOREIGN KEY ("network_id") REFERENCES "ip_networks" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- create "ip_addresses" table
CREATE TABLE "ip_addresses" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "block_id" uuid NOT NULL,
  "ip" character varying(15) NOT NULL,
  "kind" character varying(8) NOT NULL,
  "mac" character varying(17) NOT NULL,
  "assigned_to" character varying(100) NOT NULL,
  "in_use" boolean NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_ip_blocks_addresses" FOREIGN KEY ("block_id") REFERENCES "ip_blocks" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "ck_ip_addresses_kind" CHECK ((kind)::text = ANY ((ARRAY['dhcp'::character varying, 'static'::character varying, 'held'::character varying])::text[]))
);
-- create index "idx_ip_addresses_block_id" to table: "ip_addresses"
CREATE INDEX "idx_ip_addresses_block_id" ON "ip_addresses" ("block_id");
-- create index "ux_ip_addresses_ip" to table: "ip_addresses"
CREATE UNIQUE INDEX "ux_ip_addresses_ip" ON "ip_addresses" ("ip");
-- create "ip_network_clusters" table
CREATE TABLE "ip_network_clusters" (
  "hive_id" uuid NOT NULL,
  "network_id" uuid NOT NULL,
  PRIMARY KEY ("hive_id"),
  CONSTRAINT "fk_ip_network_clusters_hive" FOREIGN KEY ("hive_id") REFERENCES "hives" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "fk_ip_networks_clusters" FOREIGN KEY ("network_id") REFERENCES "ip_networks" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- create index "idx_ip_network_clusters_network_id" to table: "ip_network_clusters"
CREATE INDEX "idx_ip_network_clusters_network_id" ON "ip_network_clusters" ("network_id");

-- +goose Down
-- reverse: create index "idx_ip_network_clusters_network_id" to table: "ip_network_clusters"
DROP INDEX "idx_ip_network_clusters_network_id";
-- reverse: create "ip_network_clusters" table
DROP TABLE "ip_network_clusters";
-- reverse: create index "ux_ip_addresses_ip" to table: "ip_addresses"
DROP INDEX "ux_ip_addresses_ip";
-- reverse: create index "idx_ip_addresses_block_id" to table: "ip_addresses"
DROP INDEX "idx_ip_addresses_block_id";
-- reverse: create "ip_addresses" table
DROP TABLE "ip_addresses";
-- reverse: create "dhcp_services" table
DROP TABLE "dhcp_services";
-- reverse: create index "ux_dhcp_servers_role" to table: "dhcp_servers"
DROP INDEX "ux_dhcp_servers_role";
-- reverse: create "dhcp_servers" table
DROP TABLE "dhcp_servers";
-- reverse: create index "idx_dhcp_pools_block_id" to table: "dhcp_pools"
DROP INDEX "idx_dhcp_pools_block_id";
-- reverse: create "dhcp_pools" table
DROP TABLE "dhcp_pools";
-- reverse: create "dhcp_subnets" table
DROP TABLE "dhcp_subnets";
-- reverse: create index "ux_ip_blocks_cidr" to table: "ip_blocks"
DROP INDEX "ux_ip_blocks_cidr";
-- reverse: create index "idx_ip_blocks_network_id" to table: "ip_blocks"
DROP INDEX "idx_ip_blocks_network_id";
-- reverse: create "ip_blocks" table
DROP TABLE "ip_blocks";
-- reverse: create index "ux_ip_networks_name" to table: "ip_networks"
DROP INDEX "ux_ip_networks_name";
-- reverse: create "ip_networks" table
DROP TABLE "ip_networks";
