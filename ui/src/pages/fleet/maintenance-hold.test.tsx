import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { Hypervisors } from './hypervisors';

type Sent = { url: string; method: string; body?: unknown };

const NODE = {
  id: 'hv1',
  hive_id: 'h1',
  hive_name: 'dc1',
  name: 'fw-hv01',
  address: '10.0.0.1',
  schedulable: true,
  provisioning_state: 'provisioned',
  departure_refusals: [],
  allocatable: { cpu: 8, ram_gb: 64, disk_gb: 500 },
  observed: { cpu: 8, ram_gb: 64, disk_gb: 500 },
};

function stubApi(node: Record<string, unknown>) {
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
      if (method === 'PUT' || method === 'DELETE') return json({ hypervisor_id: 'hv1' });
      if (url.includes('/fleet/fleetless')) return json({ hosts: [] });
      if (url.includes('/fleet/hives')) {
        return json({ hives: [{ id: 'h1', name: 'dc1', provider: 'proxmox', node_count: 1 }] });
      }
      if (url.includes('/fleet/hypervisors')) return json({ hypervisors: [node] });
      return json({});
    }),
  );
  return sent;
}

function renderPage() {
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
}

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('maintenance hold', () => {
  it('places a hold only with a reason', async () => {
    const sent = stubApi(NODE);
    renderPage();
    const user = userEvent.setup();
    await user.click(await screen.findByRole('button', { name: 'Hold' }));
    const place = screen.getByRole('button', { name: 'Place hold' });
    expect((place as HTMLButtonElement).disabled).toBe(true);

    await user.type(screen.getByLabelText('Reason'), '  carries the edge firewalls ');
    await user.click(place);
    await waitFor(() => {
      const put = sent.find((s) => s.method === 'PUT');
      expect(put?.url).toContain('/fleet/hypervisors/hv1/maintenance/hold');
      expect(put?.body).toEqual({ reason: 'carries the edge firewalls' });
    });
  });

  it('shows a held host and releases it', async () => {
    const sent = stubApi({
      ...NODE,
      maintenance_hold_at: '2026-11-30T10:00:00Z',
      maintenance_hold_reason: 'firewalls',
    });
    renderPage();
    const user = userEvent.setup();
    const badge = await screen.findByText('maintenance hold');
    expect(badge.getAttribute('title')).toContain('firewalls');

    await user.click(screen.getByRole('button', { name: 'Release hold' }));
    await waitFor(() => {
      const del = sent.find((s) => s.method === 'DELETE');
      expect(del?.url).toContain('/fleet/hypervisors/hv1/maintenance/hold');
    });
  });
});
