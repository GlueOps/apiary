-- +goose Up
-- modify "dhcp_servers" table
ALTER TABLE "dhcp_servers" ADD COLUMN "ha_cert" character varying(4096) NOT NULL DEFAULT '', ADD COLUMN "ha_state" character varying(32) NOT NULL DEFAULT '', ADD COLUMN "ha_partner_unreachable" boolean NOT NULL DEFAULT false;

-- +goose Down
-- reverse: modify "dhcp_servers" table
ALTER TABLE "dhcp_servers" DROP COLUMN "ha_partner_unreachable", DROP COLUMN "ha_state", DROP COLUMN "ha_cert";
