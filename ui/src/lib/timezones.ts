/**
 * Every IANA zone this browser knows, plus UTC and whatever `current` is.
 *
 * `current` is kept even when it is not in the browser's list: an existing
 * window may use an alias the server accepts (Zulu, US/Eastern), and an edit
 * must not silently replace it just because the browser lists only canonical
 * names. The server validates on save either way.
 */
export function timeZones(current?: string): string[] {
  const listed =
    typeof Intl.supportedValuesOf === 'function' ? Intl.supportedValuesOf('timeZone') : [];
  const all = new Set<string>(['UTC', ...listed]);
  if (current) all.add(current);
  return [...all].sort((a, b) => a.localeCompare(b));
}

/** "new york" finds America/New_York; "dub" finds Europe/Dublin. */
export function matchZone(zone: string, query: string): boolean {
  const q = query
    .trim()
    .toLowerCase()
    .replace(/[\s_]+/g, ' ');
  if (!q) return true;
  return zone.toLowerCase().replace(/[_/]+/g, ' ').includes(q) || zone.toLowerCase().includes(q);
}
