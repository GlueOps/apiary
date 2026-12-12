import type { DhcpPool, IpamUsage } from '@/sdk/types.gen';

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
  return {
    used: u.used,
    // Recorded for something, but nothing has it now.
    setAside: u.held + u.reserved - u.reserved_in_use,
    pool: u.pool,
    free: u.free,
  };
}

export const KIND_LABEL = {
  dhcp: 'DHCP',
  static: 'Static',
  held: 'Held',
} as const;
