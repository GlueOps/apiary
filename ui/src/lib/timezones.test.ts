import { describe, expect, it } from 'vitest';

import { matchZone, timeZones } from './timezones';

describe('timeZones', () => {
  it('lists real IANA zones and UTC', () => {
    const zones = timeZones();
    expect(zones).toContain('Europe/Dublin');
    expect(zones).toContain('UTC');
  });

  // An existing window may use an alias the server accepts but the browser does
  // not list; editing must not silently swap it out.
  it('keeps the current value even when the browser does not list it', () => {
    expect(timeZones('Zulu')).toContain('Zulu');
  });

  it('is sorted and has no duplicates', () => {
    const zones = timeZones('UTC');
    expect(new Set(zones).size).toBe(zones.length);
    expect([...zones].sort((a, b) => a.localeCompare(b))).toEqual(zones);
  });
});

describe('matchZone', () => {
  it('matches the way people type a city', () => {
    expect(matchZone('America/New_York', 'new york')).toBe(true);
    expect(matchZone('America/New_York', 'new_york')).toBe(true);
    expect(matchZone('Europe/Dublin', 'dub')).toBe(true);
    expect(matchZone('Europe/Dublin', 'europe/dub')).toBe(true);
  });

  it('does not match what is not there', () => {
    expect(matchZone('Europe/Dublin', 'yankee')).toBe(false);
  });

  it('matches everything on an empty query', () => {
    expect(matchZone('Europe/Dublin', '  ')).toBe(true);
  });
});
