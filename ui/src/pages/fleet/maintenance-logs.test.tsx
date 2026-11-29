import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { outcome, took } from './maintenance-format';
import { MaintenanceLogDetail, MaintenanceLogs } from './maintenance-logs';

function json(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json' },
  });
}

const counts = (c: Partial<Record<string, number>>) => ({
  total: 0,
  upgraded: 0,
  failed: 0,
  skipped: 0,
  upgrading: 0,
  pending: 0,
  ...c,
});

function aRun(id: string, extra: Record<string, unknown> = {}) {
  return {
    id,
    hive_id: 'h1',
    hive_name: 'dc1',
    standalone: false,
    schedule_name: `window ${id}`,
    trigger: 'scheduled',
    status: 'succeeded',
    stop_requested: false,
    reboot: 'if-needed',
    max_nodes_per_run: 0,
    maintenance_pct: 0,
    window_start: '2026-11-29T22:00:00Z',
    window_end: '2026-11-30T02:00:00Z',
    started_at: '2026-11-29T22:00:00Z',
    finished_at: '2026-11-29T22:40:00Z',
    counts: counts({ total: 5, upgraded: 5 }),
    nodes: [],
    ...extra,
  };
}

/** Stubs the network; returns every URL requested. */
function stubApi(handler: (url: URL) => Response | undefined) {
  const seen: URL[] = [];
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: Request) => {
      const url = new URL(input.url);
      seen.push(url);
      const r = handler(url);
      if (r) return r;
      if (url.pathname.endsWith('/fleet/hives'))
        return json({ hives: [{ id: 'h1', name: 'dc1' }] });
      return json({});
    }),
  );
  return seen;
}

function renderAt(path: string) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path="/fleet/maintenance-logs" element={<MaintenanceLogs />} />
          <Route path="/fleet/maintenance-logs/:id" element={<MaintenanceLogDetail />} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('outcome and took', () => {
  it('says what a run did', () => {
    expect(outcome({ counts: counts({ total: 5, upgraded: 4, skipped: 1 }) })).toBe(
      '4 of 5 upgraded · 1 skipped',
    );
    expect(outcome({ counts: counts({ total: 3, upgraded: 1, failed: 1, upgrading: 1 }) })).toBe(
      '1 of 3 upgraded · 1 in progress · 1 failed',
    );
  });
  it('formats durations', () => {
    expect(took('2026-11-29T22:00:00Z', '2026-11-29T23:12:00Z')).toBe('1h 12m');
    expect(took('2026-11-29T22:00:00Z', '2026-11-29T22:00:38Z')).toBe('38s');
    expect(took('2026-11-29T22:00:00Z', undefined)).toBe('—');
  });
});

describe('MaintenanceLogs', () => {
  it('lists runs as summaries and opens one on click', async () => {
    const seen = stubApi((url) => {
      if (url.pathname.endsWith('/fleet/maintenance/runs')) {
        return json({ runs: [aRun('r1', { trigger: 'one-off' }), aRun('r2')] });
      }
      if (url.pathname.endsWith('/fleet/maintenance/runs/r1')) return json(aRun('r1'));
      return undefined;
    });
    renderAt('/fleet/maintenance-logs');

    expect(await screen.findByText('window r1')).toBeTruthy();
    expect(screen.getAllByText('5 of 5 upgraded')).toHaveLength(2);
    expect(screen.getByText('one-off')).toBeTruthy();
    const list = seen.find((u) => u.pathname.endsWith('/fleet/maintenance/runs'))!;
    expect(list.searchParams.get('summary')).toBe('true');

    await userEvent.click(screen.getByRole('row', { name: /Open run window r1/ }));
    expect(await screen.findByRole('heading', { name: /window r1/ })).toBeTruthy();
  });

  it('pages back with the cursor the API returned', async () => {
    const seen = stubApi((url) => {
      if (!url.pathname.endsWith('/fleet/maintenance/runs')) return undefined;
      return url.searchParams.get('before')
        ? json({ runs: [aRun('old')] })
        : json({ runs: [aRun('new')], next_before: '2026-11-29T21:00:00Z' });
    });
    renderAt('/fleet/maintenance-logs');

    await screen.findByText('window new');
    expect(screen.queryByText('window old')).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Load older runs' }));
    expect(await screen.findByText('window old')).toBeTruthy();
    expect(screen.getByText('window new')).toBeTruthy();
    await waitFor(() =>
      expect(seen.some((u) => u.searchParams.get('before') === '2026-11-29T21:00:00Z')).toBe(true),
    );
    expect(screen.queryByRole('button', { name: 'Load older runs' })).toBeNull();
  });
});

describe('MaintenanceLogDetail', () => {
  it('shows the run, each hypervisor, and a node’s log on request', async () => {
    const seen = stubApi((url) => {
      if (url.pathname.endsWith('/fleet/maintenance/runs/r9')) {
        return json(
          aRun('r9', {
            status: 'failed',
            error: 'hv02 did not complete: the upgrade failed',
            counts: counts({ total: 2, upgraded: 1, failed: 1 }),
            nodes: [
              {
                hypervisor_id: 'a',
                name: 'hv01',
                status: 'succeeded',
                step: 'upgrade',
                task_id: 't1',
                left_cordoned: false,
                started_at: '2026-11-29T22:00:00Z',
                finished_at: '2026-11-29T22:05:00Z',
              },
              {
                hypervisor_id: 'b',
                name: 'hv02',
                status: 'failed',
                reason: 'the upgrade failed: apt said no',
                task_id: 't2',
                left_cordoned: true,
              },
            ],
          }),
        );
      }
      if (url.pathname.includes('/fleet/tasks/t2/logs')) {
        return json({
          lines: [
            { seq: 1, stream: 'agent', message: 'apt said no', logged_at: '2026-11-29T22:06:00Z' },
          ],
        });
      }
      return undefined;
    });
    renderAt('/fleet/maintenance-logs/r9');

    expect(await screen.findByText('hv02 did not complete: the upgrade failed')).toBeTruthy();
    expect(screen.getByText('1 of 2 upgraded · 1 failed')).toBeTruthy();
    expect(screen.getByText('the upgrade failed: apt said no')).toBeTruthy();
    expect(screen.getByText('left cordoned')).toBeTruthy();
    expect(screen.getByText('5m')).toBeTruthy();

    await userEvent.click(screen.getAllByRole('button', { name: 'View log' })[1]);
    await waitFor(() =>
      expect(seen.some((u) => u.pathname.includes('/fleet/tasks/t2/logs'))).toBe(true),
    );
  });

  it('lists the guests moved out and back, with what failed', async () => {
    stubApi((url) =>
      url.pathname.endsWith('/fleet/maintenance/runs/d1')
        ? json(
            aRun('d1', {
              drain_mode: 'return-home',
              nodes: [
                {
                  hypervisor_id: 'a',
                  name: 'hv01',
                  status: 'succeeded',
                  left_cordoned: false,
                  migrations: [
                    {
                      vmid: '101',
                      name: 'web',
                      from: 'hv01',
                      to: 'hv02',
                      direction: 'out',
                      status: 'moved',
                    },
                    {
                      vmid: '101',
                      name: 'web',
                      from: 'hv02',
                      to: 'hv01',
                      direction: 'back',
                      status: 'failed',
                      reason: 'not enough memory on hv01',
                    },
                  ],
                },
              ],
            }),
          )
        : undefined,
    );
    renderAt('/fleet/maintenance-logs/d1');
    expect(await screen.findByText('Guests moved')).toBeTruthy();
    expect(screen.getByText('hv01 → hv02')).toBeTruthy();
    expect(screen.getByText('hv02 → hv01')).toBeTruthy();
    expect(screen.getByText('not enough memory on hv01')).toBeTruthy();
  });

  it('says so when the run does not exist', async () => {
    stubApi((url) =>
      url.pathname.endsWith('/fleet/maintenance/runs/nope')
        ? json({ title: 'Not Found', status: 404, detail: 'no such maintenance run' }, 404)
        : undefined,
    );
    renderAt('/fleet/maintenance-logs/nope');
    expect(await screen.findByText(/no such maintenance run/)).toBeTruthy();
  });
});
