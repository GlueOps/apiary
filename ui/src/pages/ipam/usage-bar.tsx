import type { IpamUsage } from '@/sdk/types.gen';

import { usageParts } from './format';

const SEGMENTS = [
  { key: 'used', label: 'used', className: 'bg-primary' },
  { key: 'leased', label: 'leased', className: 'bg-primary/80' },
  { key: 'setAside', label: 'set aside', className: 'bg-primary/60' },
  { key: 'pool', label: 'in pools', className: 'bg-primary/25' },
] as const;

/** How a block's (or a network's) usable addresses are spent, as a bar and in words. */
export function UsageBar({ usage }: { usage: IpamUsage }) {
  const parts = usageParts(usage);
  const total = Math.max(usage.usable, 1);
  const summary = [
    ...SEGMENTS.filter((s) => parts[s.key] > 0).map((s) => `${parts[s.key]} ${s.label}`),
    `${parts.free} free of ${usage.usable}`,
  ].join(' · ');

  return (
    <div className="space-y-1">
      <div
        role="img"
        aria-label={summary}
        className="flex h-2 w-full overflow-hidden rounded-full bg-muted"
      >
        {SEGMENTS.map((s) =>
          parts[s.key] > 0 ? (
            <div
              key={s.key}
              className={s.className}
              style={{ width: `${(parts[s.key] / total) * 100}%` }}
            />
          ) : null,
        )}
      </div>
      <p className="text-xs text-muted-foreground">{summary}</p>
    </div>
  );
}
