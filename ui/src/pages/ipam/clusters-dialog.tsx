import { useState } from 'react';

import { useMutation, useQuery } from '@tanstack/react-query';

import {
  fleetHivesListOptions,
  ipamNetworksSetClustersMutation,
} from '@/sdk/@tanstack/react-query.gen';
import type { IpamNetworkView } from '@/sdk/types.gen';

import { CheckField, FormDialog } from './fields';
import { useIpamChange } from './use-ipam';

export function ClustersDialog({
  network,
  onClose,
}: {
  network: IpamNetworkView;
  onClose: () => void;
}) {
  const change = useIpamChange();
  const { data } = useQuery(fleetHivesListOptions());
  const [ids, setIds] = useState((network.clusters ?? []).map((c) => c.id));
  const save = useMutation({
    ...ipamNetworksSetClustersMutation(),
    ...change('Clusters saved', 'Could not save the clusters', onClose),
  });

  return (
    <FormDialog
      title={`Clusters on ${network.name}`}
      description="Clusters sharing a network fabric attach to one network, and its DHCP servers answer all of them."
      submit="Save"
      disabled={save.isPending}
      onClose={onClose}
      onSubmit={() => save.mutate({ path: { id: network.id }, body: { cluster_ids: ids } })}
    >
      {(data?.hives ?? []).map((h) => (
        <CheckField
          key={h.id}
          label={h.name}
          checked={ids.includes(h.id)}
          onChange={(on) => setIds((old) => (on ? [...old, h.id] : old.filter((x) => x !== h.id)))}
        />
      ))}
    </FormDialog>
  );
}
