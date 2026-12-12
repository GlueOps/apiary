import { useState } from 'react';

import { useMutation } from '@tanstack/react-query';

import {
  ipamNetworksCreateMutation,
  ipamNetworksUpdateMutation,
} from '@/sdk/@tanstack/react-query.gen';
import type { IpamNetworkView } from '@/sdk/types.gen';

import { CheckField, FormDialog, TextField } from './fields';
import { useIpamChange } from './use-ipam';

export function NetworkDialog({
  network,
  onClose,
}: {
  network?: IpamNetworkView;
  onClose: () => void;
}) {
  const change = useIpamChange();
  const [f, setF] = useState({
    name: network?.name ?? '',
    description: network?.description ?? '',
    isolated: network?.isolated ?? false,
    mac_prefix: network?.mac_prefix ?? '',
  });
  const set = (patch: Partial<typeof f>) => setF((old) => ({ ...old, ...patch }));

  const create = useMutation({
    ...ipamNetworksCreateMutation(),
    ...change('Network created', 'Could not create that network', onClose),
  });
  const update = useMutation({
    ...ipamNetworksUpdateMutation(),
    ...change('Network saved', 'Could not save that network', onClose),
  });

  return (
    <FormDialog
      title={network ? `Settings for ${network.name}` : 'New network'}
      description="One network segment and the public blocks routed to it. Clusters sharing a fabric share one of these."
      submit={network ? 'Save' : 'Create'}
      disabled={!f.name.trim() || create.isPending || update.isPending}
      onClose={onClose}
      onSubmit={() =>
        network ? update.mutate({ path: { id: network.id }, body: f }) : create.mutate({ body: f })
      }
    >
      <TextField id="ipam-name" label="Name" value={f.name} onChange={(name) => set({ name })} />
      <TextField
        id="ipam-description"
        label="Description"
        value={f.description}
        onChange={(description) => set({ description })}
      />
      <CheckField
        label="Nobody else is on this segment"
        checked={f.isolated}
        onChange={(isolated) => set({ isolated })}
        hint="Leave this off on a provider's shared network. DHCP pools and network boot then need the MAC filter, so they cannot answer other customers' machines."
      />
      <TextField
        id="ipam-prefix"
        label="MAC prefix"
        value={f.mac_prefix}
        placeholder="02:aa:bb"
        onChange={(mac_prefix) => set({ mac_prefix })}
        hint="Your VMs' MAC addresses start with this. DHCP addresses generate theirs from it."
      />
    </FormDialog>
  );
}
