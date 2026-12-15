import { useState } from 'react';

import { useMutation, useQuery } from '@tanstack/react-query';

import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Hint } from '@/pages/fleet/drain.tsx';
import {
  dhcpSetServersMutation,
  fleetHypervisorsListOptions,
} from '@/sdk/@tanstack/react-query.gen';
import type { DhcpServerBody, IpamNetworkView } from '@/sdk/types.gen';

import { FormDialog, TextField } from './fields';
import { useIpamChange } from './use-ipam';

type Role = DhcpServerBody['role'];
type Slot = Required<Omit<DhcpServerBody, 'role'>>;

const NONE = 'none';

function slotFor(network: IpamNetworkView, role: Role): Slot {
  const s = (network.dhcp_servers ?? []).find((x) => x.role === role);
  return {
    hypervisor_id: s?.hypervisor_id ?? '',
    ha_address: s?.ha_address ?? '',
    bridge: s?.bridge ?? '',
    server_identifier: s?.server_identifier ?? '',
    next_server: s?.next_server ?? '',
  };
}

export function ServersDialog({
  network,
  onClose,
}: {
  network: IpamNetworkView;
  onClose: () => void;
}) {
  const change = useIpamChange();
  const attached = new Set((network.clusters ?? []).map((c) => c.id));
  const { data } = useQuery(fleetHypervisorsListOptions());
  const nodes = (data?.hypervisors ?? []).filter((h) => h.hive_id && attached.has(h.hive_id));

  const [slots, setSlots] = useState<Record<Role, Slot>>({
    primary: slotFor(network, 'primary'),
    standby: slotFor(network, 'standby'),
  });
  const set = (role: Role, patch: Partial<Slot>) =>
    setSlots((old) => ({ ...old, [role]: { ...old[role], ...patch } }));

  const save = useMutation({
    ...dhcpSetServersMutation(),
    ...change('DHCP servers saved', 'Could not save the DHCP servers', onClose),
  });

  const roles: Role[] =
    nodes.length > 1 || slots.standby.hypervisor_id ? ['primary', 'standby'] : ['primary'];
  const pair = Boolean(slots.primary.hypervisor_id && slots.standby.hypervisor_id);
  const label = (id: string) => {
    const h = nodes.find((n) => n.id === id);
    if (!h) return id ? 'A hypervisor no longer in these clusters' : 'None';
    return `${h.name ?? h.address} (${h.hive_name})`;
  };

  return (
    <FormDialog
      title={`DHCP servers for ${network.name}`}
      description="One hypervisor needs one server. Two or more need a pair, so addresses keep being handed out when one is down."
      submit="Save"
      disabled={save.isPending}
      onClose={onClose}
      onSubmit={() =>
        save.mutate({
          path: { id: network.id },
          body: {
            servers: roles
              .filter((role) => slots[role].hypervisor_id)
              .map((role) => ({ role, ...slots[role] })),
          },
        })
      }
    >
      {nodes.length === 0 ? (
        <Hint>Attach a cluster with hypervisors in it to this network first.</Hint>
      ) : null}
      {roles.map((role) => (
        <div key={role} className="space-y-3 rounded-md border p-3">
          <div className="space-y-2">
            <Label htmlFor={`dhcp-${role}`}>
              {role === 'primary' ? 'Primary' : 'Standby (DR)'}
            </Label>
            <Select
              value={slots[role].hypervisor_id || NONE}
              onValueChange={(v) => set(role, { hypervisor_id: !v || v === NONE ? '' : v })}
            >
              <SelectTrigger id={`dhcp-${role}`}>
                <SelectValue>{label(slots[role].hypervisor_id)}</SelectValue>
              </SelectTrigger>
              <SelectContent>
                <SelectItem value={NONE}>None</SelectItem>
                {nodes.map((h) => (
                  <SelectItem key={h.id} value={h.id}>
                    {label(h.id)}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          {pair ? (
            <TextField
              id={`dhcp-${role}-ha`}
              label="HA address"
              value={slots[role].ha_address}
              placeholder="10.0.0.2"
              onChange={(ha_address) => set(role, { ha_address })}
              hint="An address on this host. The other server reaches it on TCP 8001 to keep leases in sync, so allow that between the two."
            />
          ) : null}
          {slots[role].hypervisor_id ? (
            <details className="space-y-3">
              <summary className="cursor-pointer text-xs text-muted-foreground">
                Override the network&apos;s settings on this server
              </summary>
              <TextField
                id={`dhcp-${role}-bridge`}
                label="Bridge"
                value={slots[role].bridge}
                placeholder={network.dhcp?.bridge}
                onChange={(bridge) => set(role, { bridge })}
              />
              <TextField
                id={`dhcp-${role}-identifier`}
                label="Server identifier"
                value={slots[role].server_identifier}
                placeholder={network.dhcp?.server_identifier || 'Chosen by Kea'}
                onChange={(server_identifier) => set(role, { server_identifier })}
              />
              <TextField
                id={`dhcp-${role}-next`}
                label="Network boot server"
                value={slots[role].next_server}
                placeholder={network.dhcp?.next_server || 'Off'}
                onChange={(next_server) => set(role, { next_server })}
              />
            </details>
          ) : null}
        </div>
      ))}
    </FormDialog>
  );
}
