import type { MaintenanceRunView } from '@/sdk';

/** "1h 12m", "4m", "38s" between two instants; "—" when either is missing. */
export function took(from?: string, to?: string): string {
  if (!from || !to) return '—';
  const s = Math.max(0, Math.round((Date.parse(to) - Date.parse(from)) / 1000));
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (h) return `${h}h ${m}m`;
  if (m) return `${m}m`;
  return `${s}s`;
}

/** "4 of 5 upgraded · 1 skipped · 1 failed" from a run's counts. */
export function outcome(r: Pick<MaintenanceRunView, 'counts'>): string {
  const c = r.counts;
  const parts = [`${c.upgraded} of ${c.total} upgraded`];
  if (c.upgrading) parts.push(`${c.upgrading} in progress`);
  if (c.failed) parts.push(`${c.failed} failed`);
  if (c.skipped) parts.push(`${c.skipped} skipped`);
  return parts.join(' · ');
}
