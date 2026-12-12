import { useState } from 'react';

import { useMutation } from '@tanstack/react-query';

import {
  ipamBlocksCreateMutation,
  ipamBlocksUpdateMutation,
} from '@/sdk/@tanstack/react-query.gen';
import type { IpamBlockView, IpamNetworkView } from '@/sdk/types.gen';

import { FormDialog, TextField } from './fields';
import { useIpamChange } from './use-ipam';

/** Records a public block, or changes its gateway and description. */
export function BlockDialog({
  network,
  block,
  onClose,
}: {
  network: IpamNetworkView;
  block?: IpamBlockView;
  onClose: () => void;
}) {
  const change = useIpamChange();
  const [cidr, setCidr] = useState('');
  const [gateway, setGateway] = useState(block?.gateway ?? '');
  const [description, setDescription] = useState(block?.description ?? '');
  const create = useMutation({
    ...ipamBlocksCreateMutation(),
    ...change('Block added', 'Could not add that block', onClose),
  });
  const update = useMutation({
    ...ipamBlocksUpdateMutation(),
    ...change('Block saved', 'Could not save that block', onClose),
  });

  return (
    <FormDialog
      title={block ? block.cidr : `Add a public block to ${network.name}`}
      description="Public blocks only. Private ranges are managed elsewhere."
      submit={block ? 'Save' : 'Add'}
      disabled={(!block && !cidr.trim()) || !gateway.trim() || create.isPending || update.isPending}
      onClose={onClose}
      onSubmit={() => {
        const body = { gateway: gateway.trim(), description: description.trim() };
        if (block) update.mutate({ path: { id: block.id }, body });
        else create.mutate({ path: { id: network.id }, body: { ...body, cidr: cidr.trim() } });
      }}
    >
      {block ? null : (
        <TextField
          id="ipam-cidr"
          label="Block"
          value={cidr}
          placeholder="203.0.113.0/24"
          onChange={setCidr}
        />
      )}
      <TextField
        id="ipam-gateway"
        label="Gateway"
        value={gateway}
        placeholder="203.0.113.1"
        onChange={setGateway}
      />
      <TextField
        id="ipam-block-description"
        label="Description"
        value={description}
        placeholder="Where it came from, what it is for"
        onChange={setDescription}
      />
    </FormDialog>
  );
}
