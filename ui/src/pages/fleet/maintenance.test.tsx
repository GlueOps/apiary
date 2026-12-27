import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { Maintenance } from './maintenance';

/**
 * A maintenance window reboots hypervisors, so WHICH hypervisors is the thing
 * the page must never get wrong. The API refuses a schedule that names no scope
 * rather than reading it as the standalone pool; these check the page always
 * names one, and the right one.
 */
type Sent = { url: string; method: string; body: Record<string, unknown> | null };

function json(body: unknown) {
  return new Response(JSON.stringify(body), {
    status: 200,
    headers: { 'content-type': 'application/json' },
  });
}

function stubApi(runs: unknown[] = [], schedules: unknown[] = [], strikes: unknown[] = []) {
  const sent: Sent[] = [];
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: Request) => {
      const method = input.method.toUpperCase();
      const text = method === 'GET' ? '' : await input.text();
      sent.push({ url: input.url, method, body: text ? JSON.parse(text) : null });
      if (method === 'POST' && input.url.includes('/fleet/maintenance/schedules')) {
        return new Response(JSON.stringify({ id: 's1', next_openings: [] }), {
          status: 201,
          headers: { 'content-type': 'application/json' },
        });
      }
      if (input.url.includes('/fleet/maintenance/strikes')) return json({ hypervisors: strikes });
      if (input.url.includes('/fleet/maintenance/schedules')) return json({ schedules });
      if (input.url.includes('/fleet/maintenance/runs')) return json({ runs });
      if (input.url.includes('/fleet/hypervisors')) {
        return json({
          hypervisors: [
            { id: 'hvA', name: 'hv01', hive_id: 'h1' },
            { id: 'hvB', name: 'hv02', hive_id: 'h1' },
          ],
        });
      }
      if (input.url.includes('/fleet/hives')) {
        return json({ hives: [{ id: 'h1', name: 'dc1', provider: 'proxmox' }] });
      }
      return json({});
    }),
  );
  return sent;
}

function renderPage() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter>
        <Maintenance />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('Maintenance', () => {
  it('runs now against the cluster on screen, by id, and not as standalone', async () => {
    const sent = stubApi();
    renderPage();
    await screen.findByText('dc1');

    await userEvent.click(screen.getByRole('button', { name: /run now/i }));
    await userEvent.click(await screen.findByRole('button', { name: 'Start' }));

    await waitFor(() => expect(sent.some((s) => s.method === 'POST')).toBe(true));
    const post = sent.find((s) => s.method === 'POST')!;
    expect(post.body).toMatchObject({ hive_id: 'h1', kind: 'once' });
    expect(post.body).not.toHaveProperty('standalone');
  });

  it('will not start a second run while a run-now window is still waiting to start', async () => {
    stubApi(
      [],
      [
        {
          id: 's1',
          hive_id: 'h1',
          standalone: false,
          name: 'Run now',
          kind: 'once',
          once_at: new Date().toISOString(),
          duration_minutes: 240,
          reboot: 'if-needed',
          enabled: true,
          open_now: true,
          next_openings: null,
          weekdays: null,
        },
      ],
    );
    renderPage();
    await screen.findByText('open now');
    const button = screen.getByRole('button', { name: 'Run now' }) as HTMLButtonElement;
    expect(button.disabled).toBe(true);
  });

  it('offers no Resume on a one-off window that has already happened', async () => {
    stubApi(
      [],
      [
        {
          id: 's1',
          hive_id: 'h1',
          standalone: false,
          name: 'last week',
          kind: 'once',
          once_at: '2026-10-01T02:00:00Z',
          last_window_at: '2026-10-01T02:00:00Z',
          duration_minutes: 240,
          reboot: 'if-needed',
          enabled: false,
          open_now: false,
          next_openings: null,
          weekdays: null,
        },
      ],
    );
    renderPage();
    // Finished one-offs are folded away by default; reveal it.
    await userEvent.click(await screen.findByRole('button', { name: 'Show 1 finished' }));
    await screen.findByText('last week');
    expect(screen.queryByRole('button', { name: 'Resume' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Edit last week' })).toBeNull();
    expect(screen.getByRole('button', { name: 'Delete last week' })).toBeTruthy();
  });

  it('shows why a hypervisor was skipped and that a failed one was left cordoned', async () => {
    stubApi([
      {
        id: 'r1',
        hive_id: 'h1',
        standalone: false,
        status: 'failed',
        error: 'hv2 did not complete: it upgraded but was not back within 1h0m0s',
        stop_requested: false,
        reboot: 'if-needed',
        window_start: '2026-11-01T02:00:00Z',
        window_end: '2026-11-01T04:00:00Z',
        started_at: '2026-11-01T02:00:00Z',
        nodes: [
          {
            hypervisor_id: 'a',
            name: 'hv1',
            status: 'skipped',
            reason: 'no agent is attached to this machine',
            left_cordoned: false,
          },
          {
            hypervisor_id: 'b',
            name: 'hv2',
            status: 'failed',
            reason: 'it upgraded but was not back within 1h0m0s',
            left_cordoned: true,
          },
        ],
      },
    ]);
    renderPage();
    expect(await screen.findByText('no agent is attached to this machine')).toBeTruthy();
    expect(screen.getByText('left cordoned')).toBeTruthy();
  });

  it('keeps the failure budget when a window is paused', async () => {
    const sent = stubApi(
      [],
      [
        {
          id: 's1',
          hive_id: 'h1',
          standalone: false,
          name: 'weekly',
          kind: 'recurring',
          weekdays: [0],
          start_time: '02:00',
          timezone: 'Europe/Helsinki',
          duration_minutes: 120,
          reboot: 'if-needed',
          enabled: true,
          open_now: false,
          next_openings: [],
          max_nodes_per_run: 12,
          maintenance_pct: 30,
        },
      ],
    );
    renderPage();
    expect(
      await screen.findByText(/up to 12 per run; carries on until more than 30%/),
    ).toBeTruthy();
    await userEvent.click(screen.getByRole('button', { name: 'Pause' }));
    await waitFor(() => expect(sent.some((s) => s.method === 'PUT')).toBe(true));
    // The update replaces the window: a pause that left these out would reset
    // the budget to "every node, stop at the first failure".
    expect(sent.find((s) => s.method === 'PUT')!.body).toMatchObject({
      enabled: false,
      max_nodes_per_run: 12,
      maintenance_pct: 30,
    });
  });

  const weekly = {
    id: 's1',
    hive_id: 'h1',
    hive_name: 'dc1',
    standalone: false,
    name: 'weekly',
    kind: 'recurring',
    weekdays: [0],
    start_time: '02:00',
    timezone: 'Europe/Helsinki',
    duration_minutes: 120,
    reboot: 'if-needed',
    enabled: false,
    open_now: false,
    next_openings: [],
    max_nodes_per_run: 12,
    maintenance_pct: 30,
  };

  it('edits a window in place: the change saved, everything else kept', async () => {
    const sent = stubApi([], [weekly]);
    renderPage();
    await userEvent.click(await screen.findByRole('button', { name: 'Edit weekly' }));

    // Pre-filled from the window, not blank.
    const name = await screen.findByLabelText('Name');
    expect(name).toHaveValue('weekly');
    expect(screen.getByLabelText('Opens at')).toHaveValue('02:00');
    expect(screen.getByTestId('edit-applies-next-run')).toHaveTextContent(
      'Changes apply from the next run.',
    );

    await userEvent.clear(screen.getByLabelText('Length (minutes)'));
    await userEvent.type(screen.getByLabelText('Length (minutes)'), '240');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));

    await waitFor(() => expect(sent.some((s) => s.method === 'PUT')).toBe(true));
    const put = sent.find((s) => s.method === 'PUT')!;
    expect(put.url).toContain('/fleet/maintenance/schedules/s1');
    expect(put.body).toMatchObject({
      name: 'weekly',
      kind: 'recurring',
      weekdays: [0],
      start_time: '02:00',
      timezone: 'Europe/Helsinki',
      duration_minutes: 240,
      reboot: 'if-needed',
      // A paused window stays paused: editing is not resuming.
      enabled: false,
      // The update replaces the window, so the budget must ride along.
      max_nodes_per_run: 12,
      maintenance_pct: 30,
    });
    // Scope is not editable; an edit never moves a window to another cluster.
    expect(put.body).not.toHaveProperty('hive_id');
    expect(put.body).not.toHaveProperty('standalone');
    // Editing never creates a second window.
    expect(sent.some((s) => s.method === 'POST')).toBe(false);
  });

  it('picks the time zone from a searchable list', async () => {
    const sent = stubApi([], [weekly]);
    renderPage();
    await userEvent.click(await screen.findByRole('button', { name: 'Edit weekly' }));

    const tz = await screen.findByLabelText('Time zone');
    expect(tz).toHaveValue('Europe/Helsinki');
    await userEvent.clear(tz);
    await userEvent.type(tz, 'dubl');
    await userEvent.click(await screen.findByRole('option', { name: 'Europe/Dublin' }));
    expect(tz).toHaveValue('Europe/Dublin');

    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(sent.some((s) => s.method === 'PUT')).toBe(true));
    expect(sent.find((s) => s.method === 'PUT')!.body).toMatchObject({
      timezone: 'Europe/Dublin',
    });
  });

  it('cannot save a time zone that is not in the list', async () => {
    const sent = stubApi([], [weekly]);
    renderPage();
    await userEvent.click(await screen.findByRole('button', { name: 'Edit weekly' }));

    const tz = await screen.findByLabelText('Time zone');
    await userEvent.clear(tz);
    await userEvent.type(tz, 'Yankee');
    expect(screen.queryByRole('option', { name: 'Yankee' })).toBeNull();
    await userEvent.click(screen.getByLabelText('Name')); // leave the field

    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(sent.some((s) => s.method === 'PUT')).toBe(true));
    // Free text is never committed: the window keeps the zone it had.
    expect(sent.find((s) => s.method === 'PUT')!.body).toMatchObject({
      timezone: 'Europe/Helsinki',
    });
  });

  it('sets a window to move guests away and back, onto the ticked hypervisors', async () => {
    const sent = stubApi();
    renderPage();
    await screen.findByText('dc1');
    await userEvent.click(screen.getByRole('button', { name: /new window/i }));
    await userEvent.type(await screen.findByLabelText('Name'), 'patch with drain');

    await userEvent.click(screen.getByLabelText('Move guests first'));
    await userEvent.click(await screen.findByRole('option', { name: 'Move away and back' }));
    await userEvent.click(await screen.findByRole('checkbox', { name: 'hv02' }));
    await userEvent.clear(screen.getByLabelText('Bandwidth limit (MiB/s)'));
    await userEvent.type(screen.getByLabelText('Bandwidth limit (MiB/s)'), '200');
    await userEvent.type(screen.getByLabelText('Migration network'), '10.212.0.0/24');
    await userEvent.click(screen.getByRole('button', { name: 'Schedule' }));

    await waitFor(() => expect(sent.some((s) => s.method === 'POST')).toBe(true));
    expect(sent.find((s) => s.method === 'POST')!.body).toMatchObject({
      hive_id: 'h1',
      drain_mode: 'return-home',
      drain_targets: ['hvB'],
      drain_bwlimit_mib: 200,
      migration_network: '10.212.0.0/24',
    });
  });

  it('turning drain off on an edit clears its targets', async () => {
    const sent = stubApi(
      [],
      [{ ...weekly, drain_mode: 'one-way', drain_targets: ['hvA'], drain_bwlimit_mib: 50 }],
    );
    renderPage();
    await userEvent.click(await screen.findByRole('button', { name: 'Edit weekly' }));
    expect(await screen.findByRole('checkbox', { name: 'hv01' })).toBeChecked();

    await userEvent.click(screen.getByLabelText('Move guests first'));
    await userEvent.click(await screen.findByRole('option', { name: 'Off' }));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(sent.some((s) => s.method === 'PUT')).toBe(true));
    expect(sent.find((s) => s.method === 'PUT')!.body).toMatchObject({
      drain_mode: 'off',
      drain_targets: [],
      drain_bwlimit_mib: 0,
    });
  });

  it('says a run already under way is not affected when the window is open now', async () => {
    stubApi([], [{ ...weekly, enabled: true, open_now: true }]);
    renderPage();
    await userEvent.click(await screen.findByRole('button', { name: 'Edit weekly' }));
    expect(await screen.findByTestId('edit-applies-next-run')).toHaveTextContent(
      /open now: the run already under way keeps the settings it started with/,
    );
  });

  it('says when a node is upgrading its agent before the OS', async () => {
    stubApi([
      {
        id: 'r1',
        hive_id: 'h1',
        standalone: false,
        status: 'running',
        reboot: 'if-needed',
        max_nodes_per_run: 0,
        maintenance_pct: 0,
        window_start: '2026-11-29T22:00:00Z',
        window_end: '2026-11-30T02:00:00Z',
        started_at: '2026-11-29T22:00:00Z',
        stop_requested: false,
        nodes: [
          {
            hypervisor_id: 'hv1',
            name: 'hv01',
            status: 'upgrading',
            step: 'agent',
            left_cordoned: false,
          },
          {
            hypervisor_id: 'hv2',
            name: 'hv02',
            status: 'upgrading',
            step: 'upgrade',
            left_cordoned: false,
          },
        ],
      },
    ]);
    renderPage();
    expect(await screen.findByText('upgrading agent')).toBeTruthy();
    expect(screen.getByText('upgrading')).toBeTruthy();
  });

  it('lists a flagged hypervisor in scope and acknowledges it by id', async () => {
    const sent = stubApi(
      [],
      [],
      [
        {
          hypervisor_id: 'hv-bad',
          name: 'hv7',
          hive_id: 'h1',
          strikes: 2,
          flagged: true,
          latest_at: '2026-11-20T02:30:00Z',
          latest_reason: 'the upgrade failed: dpkg exploded',
          latest_run_id: 'r9',
          schedulable: false,
        },
        {
          hypervisor_id: 'hv-other',
          name: 'loose1',
          strikes: 1,
          flagged: false,
          latest_at: '2026-11-20T02:30:00Z',
          latest_reason: 'elsewhere',
          latest_run_id: 'r8',
          schedulable: true,
        },
      ],
    );
    vi.spyOn(window, 'confirm').mockReturnValue(true);
    renderPage();
    expect(await screen.findByText('skipped until acknowledged')).toBeTruthy();
    expect(screen.getByText('cordoned')).toBeTruthy();
    // The standalone machine is not in this cluster's scope.
    expect(screen.queryByText('loose1')).toBeNull();

    await userEvent.click(screen.getByRole('button', { name: 'Acknowledge' }));
    await waitFor(() =>
      expect(
        sent.some(
          (s) =>
            s.method === 'POST' &&
            s.url.endsWith('/fleet/hypervisors/hv-bad/maintenance/acknowledge'),
        ),
      ).toBe(true),
    );
  });

  const aRun = (extra: Record<string, unknown>) => ({
    id: 'r1',
    hive_id: 'h1',
    standalone: false,
    schedule_name: 'tonight',
    status: 'failed',
    stop_requested: false,
    reboot: 'if-needed',
    window_start: '2026-11-02T02:00:00Z',
    window_end: '2026-11-02T06:00:00Z',
    started_at: '2026-11-02T02:00:00Z',
    nodes: [],
    ...extra,
  });

  it('clamps a long run error behind Show more, and wraps it', async () => {
    const long = 'dpkg is left inconsistent and could not be repaired automatically. '.repeat(8);
    stubApi([aRun({ error: long })]);
    renderPage();

    const text = await screen.findByText(long.trim());
    expect(text).toHaveAttribute('data-clamped', 'true');
    expect(text.className).toContain('line-clamp-3');
    expect(text.className).toContain('break-words');

    await userEvent.click(screen.getByRole('button', { name: 'Show more' }));
    expect(text).not.toHaveAttribute('data-clamped');
    await userEvent.click(screen.getByRole('button', { name: 'Show less' }));
    expect(text).toHaveAttribute('data-clamped', 'true');
  });

  it('shows a short run error whole, with no toggle', async () => {
    stubApi([aRun({ error: 'hv1 did not complete: exit status 100' })]);
    renderPage();
    const text = await screen.findByText('hv1 did not complete: exit status 100');
    expect(text).not.toHaveAttribute('data-clamped');
    expect(screen.queryByRole('button', { name: 'Show more' })).toBeNull();
  });

  // Table cells default to whitespace-nowrap; a long node reason in one made
  // the whole page scroll sideways.
  it('lets a long node reason wrap rather than widen the page', async () => {
    const reason =
      'the upgrade failed: detached runner: ask systemd about the step: systemctl show '.repeat(4);
    stubApi([
      aRun({
        nodes: [{ hypervisor_id: 'a', name: 'hv1', status: 'failed', reason, left_cordoned: true }],
      }),
    ]);
    renderPage();
    const text = await screen.findByText(reason.trim());
    expect(text).toHaveAttribute('data-clamped', 'true');
    expect(text.closest('td')?.className).toContain('whitespace-normal');
  });

  it('hides finished one-off windows until asked', async () => {
    stubApi(
      [],
      [
        { ...weekly, enabled: true },
        {
          ...weekly,
          id: 's2',
          name: 'Run now yesterday',
          kind: 'once',
          once_at: '2026-10-01T02:00:00Z',
          last_window_at: '2026-10-01T02:00:00Z',
          weekdays: null,
          next_openings: null,
        },
      ],
    );
    renderPage();
    await screen.findByText('weekly');
    expect(screen.queryByText('Run now yesterday')).toBeNull();

    await userEvent.click(screen.getByRole('button', { name: 'Show 1 finished' }));
    expect(await screen.findByText('Run now yesterday')).toBeTruthy();
    // Still deletable once shown.
    expect(screen.getByRole('button', { name: 'Delete Run now yesterday' })).toBeTruthy();

    await userEvent.click(screen.getByRole('button', { name: 'Hide finished' }));
    expect(screen.queryByText('Run now yesterday')).toBeNull();
  });

  it('says so when every window is a finished one-off', async () => {
    stubApi(
      [],
      [
        {
          ...weekly,
          name: 'Run now yesterday',
          kind: 'once',
          once_at: '2026-10-01T02:00:00Z',
          last_window_at: '2026-10-01T02:00:00Z',
          weekdays: null,
          next_openings: null,
        },
      ],
    );
    renderPage();
    expect(await screen.findByText(/1 finished one-off window\s+hidden/)).toBeTruthy();
  });
});
