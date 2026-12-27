import { useState } from 'react';

import { useMutation } from '@tanstack/react-query';

import { dhcpSetMutation } from '@/sdk/@tanstack/react-query.gen';
import type { IpamNetworkView } from '@/sdk/types.gen';

import { CheckField, FormDialog, TextField } from './fields';
import { useIpamChange } from './use-ipam';

/** Turns DHCP on for a network, or changes its settings. */
export function DhcpDialog({
  network,
  onClose,
}: {
  network: IpamNetworkView;
  onClose: () => void;
}) {
  const change = useIpamChange();
  const d = network.dhcp;
  const [f, setF] = useState({
    bridge: d?.bridge ?? 'vmbr_public',
    // On by default when turning DHCP on with a prefix: having your own MACs
    // is the case where ignoring everyone else's is right.
    mac_filter: d ? Boolean(d.mac_filter) : Boolean(network.mac_prefix),
    server_identifier: d?.server_identifier ?? '',
    next_server: d?.next_server ?? '',
    boot_file: d?.boot_file ?? '',
  });
  const set = (patch: Partial<typeof f>) => setF((old) => ({ ...old, ...patch }));
  const save = useMutation({
    ...dhcpSetMutation(),
    ...change(d ? 'DHCP saved' : 'DHCP turned on', 'Could not save DHCP', onClose),
  });

  return (
    <FormDialog
      title={d ? `DHCP on ${network.name}` : `Turn on DHCP for ${network.name}`}
      description="DHCP hands out the addresses you choose. Blocks are served one at a time after this."
      submit={d ? 'Save' : 'Turn on'}
      disabled={save.isPending}
      onClose={onClose}
      onSubmit={() => save.mutate({ path: { id: network.id }, body: f })}
    >
      <TextField
        id="dhcp-bridge"
        label="Bridge"
        value={f.bridge}
        onChange={(bridge) => set({ bridge })}
        hint="The host bridge Kea listens on. It needs an IPv4 address of its own, which need not be in a served block."
      />
      <CheckField
        label={`Ignore MAC addresses not starting with ${network.mac_prefix || 'the prefix'}`}
        checked={f.mac_filter}
        onChange={(mac_filter) => set({ mac_filter })}
        hint={
          network.mac_prefix
            ? 'Any VM whose MAC does not start with the prefix gets no address.'
            : "Set a MAC prefix in the network's settings first."
        }
      />
      <TextField
        id="dhcp-identifier"
        label="Server identifier"
        value={f.server_identifier}
        placeholder="Chosen by Kea"
        onChange={(server_identifier) => set({ server_identifier })}
      />
      <TextField
        id="dhcp-next"
        label="Network boot server"
        value={f.next_server}
        placeholder="Off"
        onChange={(next_server) => set({ next_server })}
      />
      <TextField
        id="dhcp-boot"
        label="Network boot file"
        value={f.boot_file}
        placeholder="debian-installer/amd64/bootnetx64.efi"
        onChange={(boot_file) => set({ boot_file })}
        hint="Offered to UEFI x86-64 machines. Leave empty to turn network boot off."
      />
    </FormDialog>
  );
}
