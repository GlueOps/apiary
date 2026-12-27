import type { DhcpPool, DhcpServerView, IpamUsage } from '@/sdk/types.gen';

/** 900 -> "15 minutes", 3600 -> "1 hour". */
export function leaseLabel(seconds: number): string {
  const [n, unit] = seconds < 3600 ? [seconds / 60, 'minute'] : [seconds / 3600, 'hour'];
  return `${n} ${unit}${n === 1 ? '' : 's'}`;
}

/** "a, b" or one per line. */
export const parseList = (text: string): string[] => text.split(/[\s,]+/).filter(Boolean);

export const formatPools = (pools: DhcpPool[] | null | undefined): string =>
  (pools ?? []).map((p) => `${p.first} - ${p.last}`).join('\n');

/** One "first - last" per line, or an error naming the line that is not. */
export function parsePools(text: string): { pools: DhcpPool[] } | { error: string } {
  const pools: DhcpPool[] = [];
  for (const line of text.split('\n').map((l) => l.trim())) {
    if (!line) continue;
    const m = /^([\d.]+)\s*-\s*([\d.]+)$/.exec(line);
    if (!m) return { error: `"${line}" is not a range, such as 203.0.113.10 - 203.0.113.50` };
    pools.push({ first: m[1], last: m[2] });
  }
  return { pools };
}

/**
 * A block's addresses in the four groups the usage bar shows. Each address is in
 * exactly one, so they add up to usable.
 */
export function usageParts(u: IpamUsage) {
  const leased = u.pool_leased ?? 0;
  return {
    // used counts pool leases; they are shown as their own part.
    used: u.used - leased,
    leased,
    // Recorded for something, but nothing has it now.
    setAside: u.held + u.reserved - u.reserved_in_use,
    pool: u.pool - leased,
    free: u.free,
  };
}

/** After this long without a lease report, the leased figures are not trusted. */
export const LEASES_STALE_MS = 10 * 60 * 1000;

/** 90 -> "1 minute", 7200 -> "2 hours". */
export function duration(seconds: number): string {
  const s = Math.max(0, Math.round(seconds));
  const [n, unit] =
    s < 60
      ? [s, 'second']
      : s < 3600
        ? [Math.floor(s / 60), 'minute']
        : s < 86400
          ? [Math.floor(s / 3600), 'hour']
          : [Math.floor(s / 86400), 'day'];
  return `${n} ${unit}${n === 1 ? '' : 's'}`;
}

/** "3 minutes ago". */
export const ago = (iso: string, now: number): string =>
  `${duration((now - Date.parse(iso)) / 1000)} ago`;

/** How recent a network's lease figures are, and whether to trust them. */
export function leasesReport(
  reportedAt: string | undefined,
  hasPrimary: boolean,
  now: number,
): { text: string; stale: boolean } | null {
  if (!hasPrimary) return null;
  if (!reportedAt) return { text: 'No leases reported yet.', stale: true };
  const stale = now - Date.parse(reportedAt) > LEASES_STALE_MS;
  return {
    text: stale
      ? `Leases last reported ${ago(reportedAt, now)}, so the leased figures may be out of date.`
      : `Leases reported ${ago(reportedAt, now)}.`,
    stale,
  };
}

const STATUS_LABEL: Record<string, string> = {
  ok: 'serving',
  standby_unsupported: 'standby not supported yet',
  install_failed: 'Kea install failed',
  kea_too_old: 'Kea too old',
  bridge_unusable: 'bridge unusable',
  invalid_config: 'config refused',
  apply_failed: 'apply failed',
  foreign_config: 'Kea configured by hand',
  waiting_for_peer: 'waiting for its partner',
  partner_unreachable: "can't reach its partner",
  ha_address_unusable: 'HA address not on this host',
};

/** Shown when Kea runs but cannot reach its partner, which the agent does not report as a failure. */
export const PARTNER_UNREACHABLE_NOTE =
  "Kea can't reach its partner's HA listener. Allow TCP 8001 between the two servers' HA addresses.";

/** What a DHCP server's agent last said, for a badge. */
export function serverStatus(s: DhcpServerView): {
  label: string;
  tone: 'ok' | 'pending' | 'problem';
  note?: string;
} {
  if (!s.status) return { label: 'waiting for its agent', tone: 'pending' };
  if (s.status === 'waiting_for_peer') {
    return { label: STATUS_LABEL.waiting_for_peer, tone: 'pending' };
  }
  if (s.status !== 'ok') {
    return { label: STATUS_LABEL[s.status] ?? s.status, tone: 'problem' };
  }
  if (!s.in_sync) return { label: 'applying changes', tone: 'pending' };
  const note = s.ha_partner_unreachable ? PARTNER_UNREACHABLE_NOTE : undefined;
  switch (s.ha_state) {
    case undefined:
    case '':
      return { label: 'serving', tone: 'ok' };
    case 'hot-standby':
      if (s.ha_partner_unreachable) {
        return { label: "can't reach its partner", tone: 'problem', note };
      }
      return s.role === 'primary'
        ? { label: 'serving', tone: 'ok' }
        : { label: 'standing by', tone: 'ok' };
    case 'partner-down':
      return { label: 'serving alone, partner down', tone: 'problem', note };
    case 'waiting':
    case 'syncing':
    case 'ready':
    case 'communication-recovery':
      return { label: 'joining its partner', tone: 'pending', note };
    default:
      return { label: s.ha_state ?? 'serving', tone: 'pending', note };
  }
}

export const KIND_LABEL = {
  dhcp: 'DHCP',
  static: 'Static',
  held: 'Held',
} as const;
