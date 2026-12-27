import { useState } from 'react';

import { useMutation } from '@tanstack/react-query';

import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Hint } from '@/pages/fleet/drain.tsx';
import { dhcpServeBlockMutation } from '@/sdk/@tanstack/react-query.gen';
import type { IpamBlockView } from '@/sdk/types.gen';

import { FormDialog, TextField } from './fields';
import { formatPools, leaseLabel, parseList, parsePools } from './format';
import { useIpamChange } from './use-ipam';

/** Serves a block with DHCP, or changes how. */
export function ServeDialog({
  block,
  leaseOptions,
  onClose,
}: {
  block: IpamBlockView;
  leaseOptions: number[];
  onClose: () => void;
}) {
  const change = useIpamChange();
  const d = block.dhcp;
  const [dns, setDns] = useState((d?.dns_servers ?? ['1.1.1.1', '8.8.8.8']).join(', '));
  const [lease, setLease] = useState(d?.lease_seconds ?? 3600);
  const [pools, setPools] = useState(formatPools(d?.pools));
  const save = useMutation({
    ...dhcpServeBlockMutation(),
    ...change(d ? 'DHCP settings saved' : 'Block served', 'Could not serve that block', onClose),
  });

  const parsed = parsePools(pools);
  const error = 'error' in parsed ? parsed.error : null;

  return (
    <FormDialog
      title={d ? `DHCP for ${block.cidr}` : `Serve ${block.cidr} with DHCP`}
      description={`Clients are given ${block.gateway} as their gateway.`}
      submit={d ? 'Save' : 'Serve'}
      disabled={error !== null || save.isPending}
      onClose={onClose}
      onSubmit={() => {
        if ('error' in parsed) return;
        save.mutate({
          path: { id: block.id },
          body: { dns_servers: parseList(dns), lease_seconds: lease, pools: parsed.pools },
        });
      }}
    >
      <TextField id="dhcp-dns" label="DNS servers" value={dns} onChange={setDns} />
      <div className="space-y-2">
        <Label htmlFor="dhcp-lease">Lease time</Label>
        <Select value={String(lease)} onValueChange={(v) => setLease(Number(v ?? 3600))}>
          <SelectTrigger id="dhcp-lease">
            <SelectValue>{leaseLabel(lease)}</SelectValue>
          </SelectTrigger>
          <SelectContent>
            {leaseOptions.map((s) => (
              <SelectItem key={s} value={String(s)}>
                {leaseLabel(s)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Hint>
          Short leases free the addresses of deleted VMs sooner. Long ones let running VMs keep
          theirs through a longer outage.
        </Hint>
      </div>
      <div className="space-y-2">
        <Label htmlFor="dhcp-pools">Pools</Label>
        <textarea
          id="dhcp-pools"
          rows={3}
          className="w-full rounded-md border bg-transparent px-3 py-2 font-mono text-xs"
          value={pools}
          placeholder="203.0.113.10 - 203.0.113.50"
          onChange={(e) => setPools(e.target.value)}
        />
        {error ? (
          <p className="text-xs text-destructive">{error}</p>
        ) : (
          <Hint>
            One range per line. Leave empty to hand out only the DHCP addresses you record.
          </Hint>
        )}
      </div>
    </FormDialog>
  );
}
