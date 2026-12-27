import { useEffect, useState } from 'react';

import { IconAlertTriangle, IconPlus, IconTrash } from '@tabler/icons-react';
import { useMutation, useQuery } from '@tanstack/react-query';

import { ConfirmDestructive } from '@/components/confirm-destructive';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { apiErrorMessage } from '@/pages/fleet/api-error';
import { Hint } from '@/pages/fleet/drain.tsx';
import {
  dhcpDisableMutation,
  dhcpStopServingBlockMutation,
  ipamBlocksDeleteMutation,
  ipamNetworksDeleteMutation,
  ipamNetworksListOptions,
} from '@/sdk/@tanstack/react-query.gen';
import type { DhcpServerView, IpamBlockView, IpamNetworkView } from '@/sdk/types.gen';

import { AddAddressesDialog, AddressTable } from './addresses';
import { BlockDialog } from './block-dialog';
import { ClustersDialog } from './clusters-dialog';
import { DhcpDialog } from './dhcp-dialog';
import { leaseLabel, leasesReport, serverStatus } from './format';
import { LeaseTable } from './leases';
import { NetworkDialog } from './network-dialog';
import { ServeDialog } from './serve-dialog';
import { ServersDialog } from './servers-dialog';
import { UsageBar } from './usage-bar';
import { useIpamChange } from './use-ipam';

type Open = 'settings' | 'clusters' | 'block' | 'delete' | 'dhcp' | 'servers' | 'dhcp-off' | null;

export function IpNetworks() {
  const { data, isLoading, error } = useQuery(ipamNetworksListOptions());
  const [creating, setCreating] = useState(false);
  const networks = data?.networks ?? [];

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader className="flex flex-row items-start justify-between gap-4">
          <div>
            <CardTitle>IP addresses</CardTitle>
            <CardDescription>
              The public blocks routed to your hypervisors, what each address is used for, and the
              DHCP that hands them out.
            </CardDescription>
          </div>
          <Button onClick={() => setCreating(true)}>
            <IconPlus className="size-4" />
            New network
          </Button>
        </CardHeader>
        <CardContent className="space-y-2">
          <Hint>
            A network&apos;s DHCP servers apply changes within a minute, and whichever one is
            serving reports its leases back. With a standby, the two run as a pair: the standby
            takes over about 30 seconds after the primary stops answering. They reach each other on
            TCP 8001 at their HA addresses, so allow that between them.
          </Hint>
          {isLoading ? <p className="text-sm text-muted-foreground">Loading…</p> : null}
          {error ? (
            <p className="text-sm text-destructive">
              {apiErrorMessage(error, 'Could not load the networks')}
            </p>
          ) : null}
          {data && networks.length === 0 ? (
            <p className="text-sm text-muted-foreground">No networks yet.</p>
          ) : null}
        </CardContent>
      </Card>

      {networks.map((n) => (
        <NetworkCard key={n.id} network={n} leaseOptions={data?.lease_options ?? []} />
      ))}

      {creating ? <NetworkDialog onClose={() => setCreating(false)} /> : null}
    </div>
  );
}

function NetworkCard({
  network,
  leaseOptions,
}: {
  network: IpamNetworkView;
  leaseOptions: number[];
}) {
  const change = useIpamChange();
  const [open, setOpen] = useState<Open>(null);
  const close = () => setOpen(null);
  const remove = useMutation({
    ...ipamNetworksDeleteMutation(),
    ...change('Network deleted', 'Could not delete that network', close),
  });
  const dhcpOff = useMutation({
    ...dhcpDisableMutation(),
    ...change('DHCP turned off', 'Could not turn DHCP off', close),
  });
  const clusters = network.clusters ?? [];
  const servers = network.dhcp_servers ?? [];
  const blocks = network.blocks ?? [];
  const dhcp = network.dhcp;
  const now = useNow();
  const report = dhcp
    ? leasesReport(
        network.leases_reported_at,
        servers.some((s) => s.role === 'primary'),
        now,
      )
    : null;

  return (
    <Card>
      <CardHeader className="flex flex-row flex-wrap items-start justify-between gap-4">
        <div className="space-y-1">
          <CardTitle className="flex flex-wrap items-center gap-2">
            {network.name}
            <Badge variant="outline">{network.isolated ? 'isolated' : 'shared segment'}</Badge>
            <Badge variant={dhcp ? 'secondary' : 'outline'}>{dhcp ? 'DHCP on' : 'DHCP off'}</Badge>
            {dhcp?.mac_filter ? <Badge variant="secondary">only {network.mac_prefix}</Badge> : null}
            {dhcp?.boot_file ? <Badge variant="secondary">network boot</Badge> : null}
          </CardTitle>
          <CardDescription>{network.description}</CardDescription>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button variant="outline" size="sm" onClick={() => setOpen('settings')}>
            Settings
          </Button>
          <Button variant="outline" size="sm" onClick={() => setOpen('clusters')}>
            Clusters
          </Button>
          <Button variant="outline" size="sm" onClick={() => setOpen('block')}>
            <IconPlus className="size-4" />
            Block
          </Button>
          <Button
            variant="outline"
            size="sm"
            aria-label={`Delete ${network.name}`}
            onClick={() => setOpen('delete')}
          >
            <IconTrash className="size-4" />
          </Button>
        </div>
      </CardHeader>
      <CardContent className="space-y-4">
        {(network.warnings ?? []).map((w) => (
          <p key={w} className="flex gap-2 text-sm text-amber-600">
            <IconAlertTriangle className="mt-0.5 size-4 shrink-0" aria-hidden />
            {w}
          </p>
        ))}
        {blocks.length > 1 ? <UsageBar usage={network.usage} /> : null}
        <dl className="grid gap-x-6 gap-y-1 text-sm sm:grid-cols-[auto_1fr]">
          <dt className="text-muted-foreground">Clusters</dt>
          <dd>{clusters.map((c) => c.name).join(', ') || 'None'}</dd>
          <dt className="text-muted-foreground">MAC prefix</dt>
          <dd className="font-mono text-xs">{network.mac_prefix || 'None'}</dd>
        </dl>

        <section className="space-y-2 rounded-md border p-4">
          <div className="flex flex-wrap items-start justify-between gap-2">
            <div>
              <h3 className="text-sm font-medium">DHCP</h3>
              <p className="text-xs text-muted-foreground">
                {dhcp
                  ? `Servers: ${servers.map((s) => `${s.hypervisor_name} (${s.role})`).join(', ') || 'none'} · bridge ${dhcp.bridge}`
                  : 'Off. Addresses here are recorded, and nothing hands them out.'}
              </p>
              {dhcp ? <ServerStatuses servers={servers} /> : null}
              {report ? (
                <p
                  className={`text-xs ${report.stale ? 'text-amber-600' : 'text-muted-foreground'}`}
                >
                  {report.text}
                </p>
              ) : null}
            </div>
            <div className="flex gap-2">
              {dhcp ? (
                <>
                  <Button variant="outline" size="sm" onClick={() => setOpen('servers')}>
                    Servers
                  </Button>
                  <Button variant="outline" size="sm" onClick={() => setOpen('dhcp')}>
                    DHCP settings
                  </Button>
                  <Button variant="outline" size="sm" onClick={() => setOpen('dhcp-off')}>
                    Turn off
                  </Button>
                </>
              ) : (
                <Button variant="outline" size="sm" onClick={() => setOpen('dhcp')}>
                  Turn on DHCP
                </Button>
              )}
            </div>
          </div>
        </section>

        {blocks.map((b) => (
          <BlockSection
            key={b.id}
            network={network}
            block={b}
            leaseOptions={leaseOptions}
            now={now}
          />
        ))}
      </CardContent>

      {open === 'settings' ? <NetworkDialog network={network} onClose={close} /> : null}
      {open === 'clusters' ? <ClustersDialog network={network} onClose={close} /> : null}
      {open === 'block' ? <BlockDialog network={network} onClose={close} /> : null}
      {open === 'dhcp' ? <DhcpDialog network={network} onClose={close} /> : null}
      {open === 'servers' ? <ServersDialog network={network} onClose={close} /> : null}
      <ConfirmDestructive
        open={open === 'dhcp-off'}
        onOpenChange={(o) => !o && close()}
        title={`Turn off DHCP on ${network.name}?`}
        description="The blocks and addresses stay recorded."
        consequences={['Refused while any server is assigned or any block is served.']}
        confirmLabel="Turn off"
        pendingLabel="Turning off…"
        pending={dhcpOff.isPending}
        onConfirm={() => dhcpOff.mutate({ path: { id: network.id } })}
      />
      <ConfirmDestructive
        open={open === 'delete'}
        onOpenChange={(o) => !o && close()}
        title={`Delete ${network.name}?`}
        description="Removes the network from APIary."
        consequences={['Its blocks, addresses and DHCP settings are deleted with it.']}
        confirmLabel="Delete network"
        pendingLabel="Deleting…"
        pending={remove.isPending}
        onConfirm={() => remove.mutate({ path: { id: network.id } })}
      />
    </Card>
  );
}

function BlockSection({
  network,
  block,
  leaseOptions,
  now,
}: {
  network: IpamNetworkView;
  block: IpamBlockView;
  leaseOptions: number[];
  now: number;
}) {
  const change = useIpamChange();
  const [open, setOpen] = useState<'edit' | 'add' | 'serve' | 'unserve' | 'delete' | null>(null);
  const close = () => setOpen(null);
  const remove = useMutation({
    ...ipamBlocksDeleteMutation(),
    ...change('Block removed', 'Could not remove that block', close),
  });
  const unserve = useMutation({
    ...dhcpStopServingBlockMutation(),
    ...change('Block no longer served', 'Could not stop serving that block', close),
  });
  const d = block.dhcp;
  const pools = d?.pools ?? [];

  return (
    <section className="space-y-3 rounded-md border p-4">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <div>
          <h3 className="font-mono text-sm font-medium">{block.cidr}</h3>
          {block.description ? (
            <p className="text-xs text-muted-foreground">{block.description}</p>
          ) : null}
          <p className="text-xs text-muted-foreground">
            Gateway {block.gateway} ·{' '}
            {d
              ? `DHCP, ${leaseLabel(d.lease_seconds)} lease, ${
                  pools.length
                    ? `pool ${pools.map((p) => `${p.first} - ${p.last}`).join(', ')}`
                    : 'recorded addresses only'
                }`
              : 'not served by DHCP'}
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button variant="outline" size="sm" onClick={() => setOpen('add')}>
            <IconPlus className="size-4" />
            Addresses
          </Button>
          <Button variant="outline" size="sm" onClick={() => setOpen('edit')}>
            Edit
          </Button>
          {network.dhcp ? (
            <Button variant="outline" size="sm" onClick={() => setOpen('serve')}>
              {d ? 'DHCP' : 'Serve with DHCP'}
            </Button>
          ) : null}
          {d ? (
            <Button variant="outline" size="sm" onClick={() => setOpen('unserve')}>
              Stop serving
            </Button>
          ) : null}
          <Button
            variant="outline"
            size="sm"
            aria-label={`Remove ${block.cidr}`}
            onClick={() => setOpen('delete')}
          >
            <IconTrash className="size-4" />
          </Button>
        </div>
      </div>
      <UsageBar usage={block.usage} />
      {(block.addresses ?? []).length ? <AddressTable block={block} /> : null}
      <LeaseTable leases={block.leases ?? []} now={now} />

      {open === 'edit' ? <BlockDialog network={network} block={block} onClose={close} /> : null}
      {open === 'add' ? (
        <AddAddressesDialog block={block} macPrefix={network.mac_prefix} onClose={close} />
      ) : null}
      {open === 'serve' ? (
        <ServeDialog block={block} leaseOptions={leaseOptions} onClose={close} />
      ) : null}
      <ConfirmDestructive
        open={open === 'unserve'}
        onOpenChange={(o) => !o && close()}
        title={`Stop serving ${block.cidr} with DHCP?`}
        description="The block and its addresses stay recorded."
        consequences={[
          'Its pools are removed.',
          'Refused while any address in it is a DHCP address: make those static, or free them, first.',
        ]}
        confirmLabel="Stop serving"
        pendingLabel="Stopping…"
        pending={unserve.isPending}
        onConfirm={() => unserve.mutate({ path: { id: block.id } })}
      />
      <ConfirmDestructive
        open={open === 'delete'}
        onOpenChange={(o) => !o && close()}
        title={`Remove ${block.cidr}?`}
        description={`Removes this block from ${network.name}.`}
        consequences={['Its addresses and DHCP settings are deleted with it.']}
        confirmLabel="Remove block"
        pendingLabel="Removing…"
        pending={remove.isPending}
        onConfirm={() => remove.mutate({ path: { id: block.id } })}
      />
    </section>
  );
}

/** The time, refreshed each minute, so report ages move on their own. */
function useNow(): number {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 60_000);
    return () => clearInterval(t);
  }, []);
  return now;
}

const TONE = {
  ok: 'secondary',
  pending: 'outline',
  problem: 'destructive',
} as const;

/** What each DHCP server's agent last said. */
function ServerStatuses({ servers }: { servers: DhcpServerView[] }) {
  if (servers.length === 0) return null;
  return (
    <ul className="mt-1 space-y-1">
      {servers.map((s) => {
        const st = serverStatus(s);
        return (
          <li key={s.hypervisor_id} className="flex flex-wrap items-center gap-2 text-xs">
            <span>{s.hypervisor_name}</span>
            <Badge variant={TONE[st.tone]}>{st.label}</Badge>
            {st.tone === 'problem' && s.status_detail ? (
              <span className="text-muted-foreground">{s.status_detail}</span>
            ) : st.note ? (
              <span className="text-muted-foreground">{st.note}</span>
            ) : null}
          </li>
        );
      })}
    </ul>
  );
}
