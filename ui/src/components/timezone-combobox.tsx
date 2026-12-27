import { useMemo } from 'react';

import { Combobox } from '@base-ui/react/combobox';

import { matchZone, timeZones } from '@/lib/timezones';
import { cn } from '@/lib/utils';

/**
 * A searchable time-zone picker. Typing filters; only a listed zone can be
 * chosen, so a typo cannot be saved — free text that matches nothing reverts to
 * the current zone when the field loses focus.
 */
export function TimezoneCombobox({
  id,
  value,
  onChange,
}: {
  id?: string;
  value: string;
  onChange: (zone: string) => void;
}) {
  const zones = useMemo(() => timeZones(value), [value]);
  return (
    <Combobox.Root
      items={zones}
      value={value}
      onValueChange={(v) => {
        if (typeof v === 'string' && v) onChange(v);
      }}
      filter={matchZone}
      limit={100}
      autoHighlight
    >
      <Combobox.Input
        id={id}
        placeholder="Search, e.g. Dublin"
        className={cn(
          'h-8 w-full min-w-0 rounded-lg border border-input bg-transparent px-2.5 py-1 text-base transition-colors outline-none placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 md:text-sm dark:bg-input/30',
        )}
      />
      <Combobox.Portal>
        <Combobox.Positioner sideOffset={4} className="isolate z-50">
          <Combobox.Popup className="relative isolate z-50 max-h-64 w-(--anchor-width) min-w-56 overflow-y-auto rounded-lg bg-popover p-1 text-popover-foreground shadow-md ring-1 ring-foreground/10">
            <Combobox.Empty className="px-1.5 py-1 text-sm text-muted-foreground empty:hidden">
              No matching time zone.
            </Combobox.Empty>
            <Combobox.List>
              {(zone: string) => (
                <Combobox.Item
                  key={zone}
                  value={zone}
                  className="flex w-full cursor-default items-center rounded-md px-1.5 py-1 text-sm outline-hidden select-none data-highlighted:bg-accent data-highlighted:text-accent-foreground data-selected:font-medium"
                >
                  {zone}
                </Combobox.Item>
              )}
            </Combobox.List>
          </Combobox.Popup>
        </Combobox.Positioner>
      </Combobox.Portal>
    </Combobox.Root>
  );
}
