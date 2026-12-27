import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { ServerVersion } from './server-version.tsx';

/** Stubs the network, not the SDK, so the generated client is exercised too. */
function stubFetch(status: number, body: unknown) {
  vi.stubGlobal(
    'fetch',
    vi.fn(
      async () =>
        new Response(JSON.stringify(body), {
          status,
          headers: { 'Content-Type': 'application/json' },
        }),
    ),
  );
}

function renderIt() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={qc}>
      <ServerVersion />
    </QueryClientProvider>,
  );
}

afterEach(() => vi.unstubAllGlobals());

describe('ServerVersion', () => {
  it('shows a release with its commit', async () => {
    stubFetch(200, { version: 'v1.4.0', commit: '2d3d7ca', date: '2026-11-29T18:20:00Z' });
    renderIt();
    expect(await screen.findByTestId('server-version')).toHaveTextContent('v1.4.0 · 2d3d7ca');
  });

  it('does not repeat a commit a source build already carries', async () => {
    stubFetch(200, { version: 'dev-2d3d7ca', commit: '2d3d7ca', date: 'unknown' });
    renderIt();
    const el = await screen.findByTestId('server-version');
    expect(el).toHaveTextContent(/^dev-2d3d7ca$/);
  });

  it('omits a commit the build did not record', async () => {
    stubFetch(200, { version: 'dev', commit: 'none', date: 'unknown' });
    renderIt();
    expect(await screen.findByTestId('server-version')).toHaveTextContent(/^dev$/);
  });

  it('renders nothing when the request fails', async () => {
    stubFetch(401, { title: 'Unauthorized', status: 401 });
    const { container } = renderIt();
    // Give the query a turn to settle, then assert the sidebar stays clean.
    await new Promise((r) => setTimeout(r, 20));
    expect(container).toBeEmptyDOMElement();
  });
});
