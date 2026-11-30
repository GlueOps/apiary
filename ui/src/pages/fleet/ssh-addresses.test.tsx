import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { Hypervisors } from './hypervisors';

type Sent = { url: string; method: string; body?: unknown };

const NODE = {
  id: 'hv3',
  hive_id: 'h1',
  hive_name: 'dc1',
  name: 'hel-hv03',
  address: '2a01:4f9:2a:1be0::2',
  observed_addresses: ['95.216.40.166', '2a01:4f9:2a:1be0::2'],
  schedulable: true,
  provisioning_state: 'provisioned',
  departure_refusals: [],
  allocatable: { cpu: 8, ram_gb: 64, disk_gb: 500 },
  observed: { cpu: 8, ram_gb: 64, disk_gb: 500 },
};

function stubApi() {
  const sent: Sent[] = [];
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: Request) => {
      const url = input.url;
      const method = input.method.toUpperCase();
      let body: unknown;
      if (method !== 'GET') body = JSON.parse((await input.clone().text()) || 'null');
      sent.push({ url, method, body });
      const json = (v: unknown) =>
        new Response(JSON.stringify(v), { headers: { 'content-type': 'application/json' } });
      if (method === 'PUT') return json({ ...NODE, management_address: '10.0.0.3' });
      if (url.includes('/fleet/fleetless')) return json({ hosts: [] });
      if (url.includes('/fleet/hives')) {
        return json({ hives: [{ id: 'h1', name: 'dc1', provider: 'proxmox', node_count: 1 }] });
      }
      if (url.includes('/fleet/hypervisors')) return json({ hypervisors: [NODE] });
      return json({});
    }),
  );
  return sent;
}

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('SSH addresses', () => {
  it('lists every address SSH will try and sets the management override', async () => {
    const sent = stubApi();
    const client = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });
    render(
      <MemoryRouter>
        <QueryClientProvider client={client}>
          <Hypervisors />
        </QueryClientProvider>
      </MemoryRouter>,
    );
    const user = userEvent.setup();
    await user.click(await screen.findByRole('button', { name: 'SSH addresses for hel-hv03' }));
    // The recorded IPv6 and the IPv4 the agent reports — the one the control plane can reach.
    expect(await screen.findByText('(reported by the agent)')).toBeTruthy();
    expect(screen.getByText(/95\.216\.40\.166/)).toBeTruthy();

    await user.type(screen.getByLabelText('Management address'), '10.0.0.3');
    await user.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      const put = sent.find((s) => s.method === 'PUT');
      expect(put?.url).toContain('/fleet/hypervisors/hv3/management-address');
      expect(put?.body).toEqual({ address: '10.0.0.3' });
    });
  });
});
