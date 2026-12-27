import type { DhcpLeaseView } from '@/sdk/types.gen';

import { ago, duration } from './format';

/** The leases the primary DHCP server last reported for one block. */
export function LeaseTable({ leases, now }: { leases: DhcpLeaseView[]; now: number }) {
  if (leases.length === 0) return null;
  return (
    <details className="text-sm">
      <summary className="cursor-pointer text-muted-foreground">
        {leases.length} {leases.length === 1 ? 'lease' : 'leases'}
      </summary>
      <div className="mt-2 overflow-x-auto">
        <table className="w-full text-left text-xs">
          <thead className="text-muted-foreground">
            <tr>
              <th className="py-1 pr-4 font-normal">Address</th>
              <th className="py-1 pr-4 font-normal">MAC</th>
              <th className="py-1 pr-4 font-normal">Hostname</th>
              <th className="py-1 pr-4 font-normal">DUID</th>
              <th className="py-1 font-normal">Expires</th>
            </tr>
          </thead>
          <tbody>
            {leases.map((l) => (
              <tr key={l.ip} className="border-t">
                <td className="py-1 pr-4 font-mono">{l.ip}</td>
                <td className="py-1 pr-4 font-mono">{l.mac}</td>
                {/* What the client called itself: shown as text, never markup. */}
                <td className="max-w-48 truncate py-1 pr-4" title={l.hostname}>
                  {l.hostname || '—'}
                </td>
                <td
                  className="max-w-48 truncate py-1 pr-4 font-mono"
                  title={l.duid || (l.client_id ? `client id ${l.client_id}` : undefined)}
                >
                  {l.duid || '—'}
                </td>
                <td className="py-1">
                  {l.state === 'declined'
                    ? 'declined'
                    : l.expires_at
                      ? expiresIn(l.expires_at, now)
                      : '—'}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </details>
  );
}

function expiresIn(iso: string, now: number): string {
  const left = (Date.parse(iso) - now) / 1000;
  return left <= 0 ? `expired ${ago(iso, now)}` : `in ${duration(left)}`;
}
