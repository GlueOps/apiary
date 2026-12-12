import { useState } from 'react';

import { IconTrash } from '@tabler/icons-react';
import { useMutation } from '@tanstack/react-query';

import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { Hint } from '@/pages/fleet/drain.tsx';
import {
  ipamAddressesCreateMutation,
  ipamAddressesDeleteMutation,
  ipamAddressesUpdateMutation,
} from '@/sdk/@tanstack/react-query.gen';
import type { IpamAddressView, IpamBlockView } from '@/sdk/types.gen';

import { FormDialog, TextField } from './fields';
import { KIND_LABEL } from './format';
import { useIpamChange } from './use-ipam';

type Kind = IpamAddressView['kind'];

const KIND_HINT: Record<Kind, string> = {
  dhcp: 'DHCP hands it to one MAC address.',
  static: 'Configured on the machine itself, such as a firewall. Pools cannot include it.',
  held: 'Set aside for later. Nothing has it yet.',
};

function KindField({
  value,
  onChange,
  served,
}: {
  value: Kind;
  onChange: (k: Kind) => void;
  served: boolean;
}) {
  const kinds: Kind[] = served ? ['dhcp', 'static', 'held'] : ['static', 'held'];
  return (
    <div className="space-y-2">
      <Label htmlFor="ipam-kind">Used for</Label>
      <Select value={value} onValueChange={(v) => v && onChange(v as Kind)}>
        <SelectTrigger id="ipam-kind">
          <SelectValue>{KIND_LABEL[value]}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          {kinds.map((k) => (
            <SelectItem key={k} value={k}>
              {KIND_LABEL[k]}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      <Hint>
        {KIND_HINT[value]}
        {served ? '' : ' Serve this block with DHCP to hand addresses out by MAC.'}
      </Hint>
    </div>
  );
}

export function AddAddressesDialog({
  block,
  macPrefix,
  onClose,
}: {
  block: IpamBlockView;
  macPrefix?: string;
  onClose: () => void;
}) {
  const change = useIpamChange();
  const served = Boolean(block.dhcp);
  const [kind, setKind] = useState<Kind>(served ? 'dhcp' : 'static');
  const [first, setFirst] = useState('');
  const [last, setLast] = useState('');
  const [mac, setMac] = useState('');
  const [assignedTo, setAssignedTo] = useState('');
  const add = useMutation({
    ...ipamAddressesCreateMutation(),
    ...change('Addresses recorded', 'Could not record those addresses', onClose),
  });
  const range = last.trim() !== '' && last.trim() !== first.trim();
  const needsMac = kind === 'dhcp' && !macPrefix;
  const askMac = kind !== 'held' && !range;

  return (
    <FormDialog
      title={`Record addresses in ${block.cidr}`}
      description="Hand addresses to VMs, or record ones something else already uses."
      submit="Add"
      disabled={!first.trim() || (needsMac && (range || !mac.trim())) || add.isPending}
      onClose={onClose}
      onSubmit={() =>
        add.mutate({
          path: { id: block.id },
          body: {
            first: first.trim(),
            last: last.trim() || undefined,
            kind,
            mac: askMac ? mac.trim() || undefined : undefined,
            assigned_to: assignedTo.trim(),
          },
        })
      }
    >
      <KindField value={kind} onChange={setKind} served={served} />
      <TextField id="ipam-first" label="Address" value={first} onChange={setFirst} />
      <TextField
        id="ipam-last"
        label="Last address"
        value={last}
        onChange={setLast}
        hint="Fill this in to record a whole range."
      />
      {askMac ? (
        <TextField
          id="ipam-mac"
          label="MAC address"
          value={mac}
          placeholder={kind === 'dhcp' && macPrefix ? `Generated from ${macPrefix}` : 'Optional'}
          onChange={setMac}
        />
      ) : null}
      {needsMac && range ? (
        <p className="text-xs text-destructive">
          Set a MAC prefix on the network to hand out a range by DHCP.
        </p>
      ) : null}
      <TextField
        id="ipam-assigned"
        label="Assigned to"
        value={assignedTo}
        placeholder="A VM, a customer, the firewall"
        onChange={setAssignedTo}
      />
    </FormDialog>
  );
}

function EditAddressDialog({
  address,
  served,
  onClose,
}: {
  address: IpamAddressView;
  served: boolean;
  onClose: () => void;
}) {
  const change = useIpamChange();
  const [kind, setKind] = useState<Kind>(address.kind);
  const [mac, setMac] = useState(address.mac ?? '');
  const [assignedTo, setAssignedTo] = useState(address.assigned_to ?? '');
  const save = useMutation({
    ...ipamAddressesUpdateMutation(),
    ...change('Address saved', 'Could not save that address', onClose),
  });
  return (
    <FormDialog
      title={address.ip}
      description="What this address is used for."
      submit="Save"
      disabled={save.isPending}
      onClose={onClose}
      onSubmit={() =>
        save.mutate({
          path: { id: address.id },
          body: {
            kind,
            mac: kind === 'held' ? '' : mac.trim(),
            assigned_to: assignedTo.trim(),
            in_use: address.in_use,
          },
        })
      }
    >
      <KindField value={kind} onChange={setKind} served={served || address.kind === 'dhcp'} />
      {kind === 'held' ? null : (
        <TextField
          id="ipam-edit-mac"
          label="MAC address"
          value={mac}
          placeholder={kind === 'dhcp' ? 'Generated from the prefix' : 'Optional'}
          onChange={setMac}
        />
      )}
      <TextField
        id="ipam-edit-assigned"
        label="Assigned to"
        value={assignedTo}
        onChange={setAssignedTo}
      />
    </FormDialog>
  );
}

function status(a: IpamAddressView): string {
  if (a.kind === 'static') return 'In use';
  if (a.kind === 'held') return 'Set aside';
  return a.in_use ? 'In use' : 'Free';
}

export function AddressTable({ block }: { block: IpamBlockView }) {
  const change = useIpamChange();
  const [editing, setEditing] = useState<IpamAddressView | null>(null);
  const update = useMutation({
    ...ipamAddressesUpdateMutation(),
    ...change('Address updated', 'Could not update that address'),
  });
  const remove = useMutation({
    ...ipamAddressesDeleteMutation(),
    ...change('Address freed', 'Could not free that address'),
  });

  return (
    <>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Address</TableHead>
            <TableHead>Used for</TableHead>
            <TableHead>MAC</TableHead>
            <TableHead>Assigned to</TableHead>
            <TableHead>Status</TableHead>
            <TableHead className="text-right">Actions</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {(block.addresses ?? []).map((a) => (
            <TableRow key={a.id}>
              <TableCell className="font-mono text-xs">{a.ip}</TableCell>
              <TableCell className="text-xs">{KIND_LABEL[a.kind]}</TableCell>
              <TableCell className="font-mono text-xs">{a.mac}</TableCell>
              <TableCell className="text-xs">{a.assigned_to}</TableCell>
              <TableCell className="text-xs text-muted-foreground">{status(a)}</TableCell>
              <TableCell>
                <div className="flex justify-end gap-2">
                  {a.kind === 'dhcp' ? (
                    <Button
                      variant="outline"
                      size="sm"
                      disabled={update.isPending}
                      onClick={() =>
                        update.mutate({
                          path: { id: a.id },
                          body: {
                            kind: a.kind,
                            mac: a.mac,
                            assigned_to: a.assigned_to,
                            in_use: !a.in_use,
                          },
                        })
                      }
                    >
                      {a.in_use ? 'Mark free' : 'Mark in use'}
                    </Button>
                  ) : null}
                  <Button variant="outline" size="sm" onClick={() => setEditing(a)}>
                    Edit
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    aria-label={`Free ${a.ip}`}
                    // An address a VM has is marked free first, so freeing the
                    // address a running VM depends on takes two decisions.
                    disabled={remove.isPending || a.in_use}
                    onClick={() => remove.mutate({ path: { id: a.id } })}
                  >
                    <IconTrash className="size-4" />
                  </Button>
                </div>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
      {editing ? (
        <EditAddressDialog
          address={editing}
          served={Boolean(block.dhcp)}
          onClose={() => setEditing(null)}
        />
      ) : null}
    </>
  );
}
