import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';

import {
  PARTNER_UNREACHABLE_NOTE,
  leaseLabel,
  leasesReport,
  parseList,
  parsePools,
  serverStatus,
  usageParts,
} from './format';
import { IpNetworks } from './networks';

const USAGE = {
  usable: 254,
  gateway: 1,
  static: 1,
  held: 0,
  reserved: 2,
  reserved_in_use: 1,
  pool: 0,
  pool_leased: 0,
  free: 250,
  used: 3,
};

const NETWORK = {
  id: 'n1',
  name: 'fabric',
  isolated: false,
  mac_prefix: '02:aa:bb',
  dhcp: { bridge: 'vmbr_public', mac_filter: true },
  clusters: [{ id: 'h1', name: 'dc1', hypervisors: 2 }],
  dhcp_servers: [{ hypervisor_id: 'hv1', hypervisor_name: 'dc1-hv1', role: 'primary' }],
  warnings: ['No DR DHCP server: more than one hypervisor, but only one runs Kea.'],
  usage: USAGE,
  blocks: [
    {
      id: 'b1',
      cidr: '203.0.113.0/24',
      gateway: '203.0.113.1',
      usage: USAGE,
      dhcp: {
        kea_id: 1,
        dns_servers: ['1.1.1.1'],
        lease_seconds: 3600,
        renew_seconds: 900,
        rebind_seconds: 1800,
        pools: [],
      },
      addresses: [
        { id: 'a0', ip: '203.0.113.35', kind: 'static', assigned_to: 'firewall', in_use: false },
        { id: 'a1', ip: '203.0.113.36', kind: 'dhcp', mac: '02:aa:bb:11:30:36', in_use: false },
        { id: 'a2', ip: '203.0.113.37', kind: 'dhcp', mac: '02:aa:bb:11:30:37', in_use: true },
      ],
    },
  ],
};

function setup(network: Record<string, unknown> = NETWORK) {
  const sent: { url: string; method: string; body: unknown }[] = [];
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: Request) => {
      const method = input.method.toUpperCase();
      const json = (v: unknown) =>
        new Response(JSON.stringify(v), { headers: { 'content-type': 'application/json' } });
      if (method !== 'GET') {
        sent.push({
          url: input.url,
          method,
          body: JSON.parse((await input.clone().text()) || 'null'),
        });
        return json(network);
      }
      if (input.url.includes('/ipam/networks')) {
        return json({ networks: [network], lease_options: [900, 3600] });
      }
      if (input.url.includes('/fleet/hives')) {
        return json({ hives: ['dc1', 'dc2'].map((name, i) => ({ id: `h${i + 1}`, name })) });
      }
      if (input.url.includes('/fleet/hypervisors')) {
        return json({
          hypervisors: [
            { id: 'hv1', name: 'dc1-hv1', hive_id: 'h1', hive_name: 'dc1' },
            { id: 'hv2', name: 'dc1-hv2', hive_id: 'h1', hive_name: 'dc1' },
            { id: 'hv3', name: 'elsewhere', hive_id: 'h9', hive_name: 'dc9' },
          ],
        });
      }
      return json({});
    }),
  );
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={client}>
      <IpNetworks />
    </QueryClientProvider>,
  );
  return { sent, user: userEvent.setup() };
}

/** The block, without its DHCP layer, on a network without DHCP. */
const UNSERVED = {
  ...NETWORK,
  dhcp: undefined,
  dhcp_servers: [],
  warnings: [],
  blocks: [{ ...NETWORK.blocks[0], dhcp: undefined, addresses: [NETWORK.blocks[0].addresses[0]] }],
};

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('IP addresses', () => {
  it('shows what is served, by what, how full it is, and what is wrong with it', async () => {
    setup();
    expect(await screen.findByText(/No DR DHCP server/)).toBeTruthy();
    expect(screen.getByText(/dc1-hv1 \(primary\)/)).toBeTruthy();
    expect(screen.getByText(/DHCP, 1 hour lease, recorded addresses only/)).toBeTruthy();
    expect(
      screen.getByRole('img', { name: '3 used · 1 set aside · 250 free of 254' }),
    ).toBeTruthy();
    expect(screen.getByText(/TCP 8001 at their HA addresses/)).toBeTruthy();
  });

  it('records a block without DHCP, and offers to turn DHCP on', async () => {
    setup(UNSERVED);
    expect(await screen.findByText(/not served by DHCP/)).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Turn on DHCP' })).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Serve with DHCP' })).toBeNull();
  });

  it('turns DHCP on with the filter, since the network has a prefix', async () => {
    const { sent, user } = setup(UNSERVED);
    await user.click(await screen.findByRole('button', { name: 'Turn on DHCP' }));
    await user.click(screen.getByRole('button', { name: 'Turn on' }));
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0].url).toContain('/dhcp/networks/n1');
    expect(sent[0].body).toMatchObject({ bridge: 'vmbr_public', mac_filter: true });
  });

  it('marks a DHCP address in use, keeping what else it has', async () => {
    const { sent, user } = setup();
    await user.click(await screen.findByRole('button', { name: 'Mark in use' }));
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0].url).toContain('/ipam/addresses/a1');
    expect(sent[0].body).toEqual({ kind: 'dhcp', mac: '02:aa:bb:11:30:36', in_use: true });
  });

  it('will not free an address a VM has', async () => {
    setup();
    const button = async (ip: string) =>
      (await screen.findByRole('button', { name: `Free ${ip}` })) as HTMLButtonElement;
    expect((await button('203.0.113.37')).disabled).toBe(true);
    expect((await button('203.0.113.36')).disabled).toBe(false);
  });

  it('hands out a range by DHCP without asking for a MAC', async () => {
    const { sent, user } = setup();
    await user.click(await screen.findByRole('button', { name: 'Addresses' }));
    expect(screen.getByLabelText('MAC address')).toBeTruthy();
    await user.type(screen.getByLabelText('Address'), '203.0.113.38');
    await user.type(screen.getByLabelText('Last address'), '203.0.113.50');
    expect(screen.queryByLabelText('MAC address')).toBeNull();
    await user.click(screen.getByRole('button', { name: 'Add' }));
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0].url).toContain('/ipam/blocks/b1/addresses');
    expect(sent[0].body).toEqual({
      first: '203.0.113.38',
      last: '203.0.113.50',
      kind: 'dhcp',
      assigned_to: '',
    });
  });

  it('records static addresses in a block DHCP does not serve', async () => {
    const { sent, user } = setup(UNSERVED);
    await user.click(await screen.findByRole('button', { name: 'Addresses' }));
    const dialog = within(await screen.findByRole('dialog'));
    expect(dialog.getByText(/Serve this block with DHCP/)).toBeTruthy();
    await user.type(dialog.getByLabelText('Address'), '203.0.113.40');
    await user.type(dialog.getByLabelText('Assigned to'), 'mail');
    await user.click(dialog.getByRole('button', { name: 'Add' }));
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0].body).toEqual({ first: '203.0.113.40', kind: 'static', assigned_to: 'mail' });
  });

  it('will not hand out a range by DHCP with nothing to generate MACs from', async () => {
    const { user } = setup({ ...NETWORK, mac_prefix: '', dhcp: { bridge: 'vmbr_public' } });
    await user.click(await screen.findByRole('button', { name: 'Addresses' }));
    await user.type(screen.getByLabelText('Address'), '203.0.113.38');
    await user.type(screen.getByLabelText('Last address'), '203.0.113.50');
    expect(screen.getByText(/Set a MAC prefix/)).toBeTruthy();
    expect((screen.getByRole('button', { name: 'Add' }) as HTMLButtonElement).disabled).toBe(true);
  });

  it('attaches a second cluster', async () => {
    const { sent, user } = setup();
    await user.click(await screen.findByRole('button', { name: 'Clusters' }));
    await user.click(await screen.findByLabelText('dc2'));
    await user.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0].url).toContain('/ipam/networks/n1/clusters');
    expect(sent[0].body).toEqual({ cluster_ids: ['h1', 'h2'] });
  });

  it('offers a standby, from attached clusters only', async () => {
    const { user } = setup();
    await user.click(await screen.findByRole('button', { name: 'Servers' }));
    const dialog = within(await screen.findByRole('dialog'));
    await waitFor(() => expect(dialog.getByLabelText('Standby (DR)')).toBeTruthy());
    await user.click(dialog.getByLabelText('Standby (DR)'));
    expect(await screen.findByRole('option', { name: 'dc1-hv2 (dc1)' })).toBeTruthy();
    expect(screen.queryByRole('option', { name: /elsewhere/ })).toBeNull();
  });

  it('creates a network', async () => {
    const { sent, user } = setup();
    await user.click(await screen.findByRole('button', { name: 'New network' }));
    await user.type(screen.getByLabelText('Name'), 'new');
    await user.type(screen.getByLabelText('MAC prefix'), '02:aa:cc');
    await user.click(screen.getByRole('button', { name: 'Create' }));
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0].body).toEqual({
      name: 'new',
      description: '',
      mac_prefix: '02:aa:cc',
      isolated: false,
    });
  });
});

describe('formats', () => {
  it('reads pools, and names the line it cannot', () => {
    expect(parsePools('192.0.2.1 - 192.0.2.9\n\n192.0.2.20-192.0.2.30')).toEqual({
      pools: [
        { first: '192.0.2.1', last: '192.0.2.9' },
        { first: '192.0.2.20', last: '192.0.2.30' },
      ],
    });
    expect(parsePools('192.0.2.0/24')).toEqual({
      error: expect.stringContaining('192.0.2.0/24'),
    });
  });

  it('reads lists and leases', () => {
    expect(parseList('1.1.1.1, 8.8.8.8')).toEqual(['1.1.1.1', '8.8.8.8']);
    expect([900, 3600, 86400].map(leaseLabel)).toEqual(['15 minutes', '1 hour', '24 hours']);
  });

  it('splits usage so every address is counted once', () => {
    const p = usageParts({ ...USAGE, held: 2, pool: 10, free: 238 });
    expect(p).toEqual({ used: 3, leased: 0, setAside: 3, pool: 10, free: 238 });
    expect(p.used + p.setAside + p.pool + p.free).toBe(254);
  });

  it('shows pool leases as their own part, counted once', () => {
    // The server's used already includes the 4 leased pool addresses.
    const p = usageParts({ ...USAGE, pool: 10, pool_leased: 4, used: 7, free: 240 });
    expect(p).toEqual({ used: 3, leased: 4, setAside: 1, pool: 6, free: 240 });
    expect(p.used + p.leased + p.setAside + p.pool + p.free).toBe(254);
  });

  it('says how old the lease figures are, and when not to trust them', () => {
    const now = Date.parse('2026-12-12T12:00:00Z');
    expect(leasesReport('2026-12-12T11:57:00Z', true, now)).toEqual({
      text: 'Leases reported 3 minutes ago.',
      stale: false,
    });
    expect(leasesReport('2026-12-12T10:00:00Z', true, now)).toEqual({
      text: 'Leases last reported 2 hours ago, so the leased figures may be out of date.',
      stale: true,
    });
    expect(leasesReport(undefined, true, now)?.stale).toBe(true);
    expect(leasesReport(undefined, false, now)).toBeNull();
  });

  it('labels what a server last reported', () => {
    const base = {
      hypervisor_id: 'hv1',
      hypervisor_name: 'hv1',
      role: 'primary' as const,
      ha_partner_unreachable: false,
      ha_cert_reported: false,
    };
    expect(serverStatus({ ...base, in_sync: false })).toEqual({
      label: 'waiting for its agent',
      tone: 'pending',
    });
    expect(serverStatus({ ...base, status: 'ok', in_sync: true }).label).toBe('serving');
    expect(serverStatus({ ...base, status: 'ok', in_sync: false }).label).toBe('applying changes');
    expect(serverStatus({ ...base, status: 'bridge_unusable', in_sync: false })).toEqual({
      label: 'bridge unusable',
      tone: 'problem',
    });
  });

  it('says what each server of a pair is doing', () => {
    const ok = {
      hypervisor_id: 'hv1',
      hypervisor_name: 'hv1',
      status: 'ok',
      in_sync: true,
      ha_partner_unreachable: false,
      ha_cert_reported: true,
    };
    const primary = { ...ok, role: 'primary' as const };
    const standby = { ...ok, role: 'standby' as const };
    expect(serverStatus({ ...primary, ha_state: 'hot-standby' })).toEqual({
      label: 'serving',
      tone: 'ok',
    });
    expect(serverStatus({ ...standby, ha_state: 'hot-standby' })).toEqual({
      label: 'standing by',
      tone: 'ok',
    });
    expect(
      serverStatus({ ...standby, ha_state: 'partner-down', ha_partner_unreachable: true }),
    ).toEqual({
      label: 'serving alone, partner down',
      tone: 'problem',
      note: PARTNER_UNREACHABLE_NOTE,
    });
    expect(
      serverStatus({ ...primary, ha_state: 'hot-standby', ha_partner_unreachable: true }).note,
    ).toContain('TCP 8001');
    expect(serverStatus({ ...standby, ha_state: 'syncing' }).label).toBe('joining its partner');
    expect(serverStatus({ ...standby, status: 'waiting_for_peer', in_sync: false })).toEqual({
      label: 'waiting for its partner',
      tone: 'pending',
    });
    expect(serverStatus({ ...standby, status: 'partner_unreachable', in_sync: false }).tone).toBe(
      'problem',
    );
  });
});

describe('DHCP convergence on the page', () => {
  const now = new Date();
  const LEASED = {
    ...NETWORK,
    leases_reported_at: new Date(now.getTime() - 2 * 60 * 60 * 1000).toISOString(),
    dhcp_servers: [
      {
        hypervisor_id: 'hv1',
        hypervisor_name: 'dc1-hv1',
        role: 'primary',
        status: 'bridge_unusable',
        status_detail: 'the bridge vmbr_public has no IPv4 address',
        in_sync: false,
      },
    ],
    blocks: [
      {
        ...NETWORK.blocks[0],
        leases: [
          {
            ip: '203.0.113.100',
            mac: '02:aa:bb:00:00:01',
            hostname: '<img src=x onerror=alert(1)>',
            duid: '000100012c3d4e5f',
            state: 'assigned',
            expires_at: new Date(now.getTime() + 30 * 60 * 1000).toISOString(),
          },
        ],
      },
    ],
  };

  it("shows each server's status, the age of the leases, and the leases", async () => {
    const { user } = setup(LEASED);
    expect(await screen.findByText('bridge unusable')).toBeTruthy();
    expect(screen.getByText(/has no IPv4 address/)).toBeTruthy();
    expect(screen.getByText(/Leases last reported 2 hours ago/)).toBeTruthy();
    await user.click(screen.getByText('1 lease'));
    expect(screen.getByText('203.0.113.100')).toBeTruthy();
    expect(screen.getByText('000100012c3d4e5f')).toBeTruthy();
  });

  it('shows a client-supplied hostname as text, never as markup', async () => {
    setup(LEASED);
    expect(await screen.findByText('<img src=x onerror=alert(1)>')).toBeTruthy();
    expect(document.querySelector('img[src="x"]')).toBeNull();
  });
});
