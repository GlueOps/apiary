import { useState } from 'react';

import { IconLock, IconLockOpen } from '@tabler/icons-react';
import { useMutation } from '@tanstack/react-query';
import { toast } from 'sonner';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  fleetMaintenanceHoldMutation,
  fleetMaintenanceReleaseMutation,
} from '@/sdk/@tanstack/react-query.gen';

import { apiErrorMessage } from './api-error';

/** A host's hold, as both hypervisor views carry it. */
export type HoldState = { heldAt?: string; reason?: string };

/**
 * The badge a held host wears wherever it is listed. The reason is the title,
 * so it is one hover away rather than a column of its own.
 */
export function MaintenanceHoldBadge({ heldAt, reason }: HoldState) {
  if (!heldAt) return null;
  return (
    <Badge
      variant="outline"
      className="border-sky-500/40 text-sky-500"
      title={`Excluded from automated maintenance since ${new Date(heldAt).toLocaleString()}${
        reason ? `: ${reason}` : ''
      }`}
    >
      maintenance hold
    </Badge>
  );
}

/**
 * Hold or release one host. A hold needs a reason, because every maintenance
 * run that skips the host shows it — "skipped" with no why is how a host goes
 * unpatched for a year with nobody remembering it was deliberate.
 */
export function MaintenanceHoldButton({
  id,
  name,
  heldAt,
  onChanged,
}: {
  id: string;
  name: string;
  heldAt?: string;
  onChanged: () => void;
}) {
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState('');

  const hold = useMutation({
    ...fleetMaintenanceHoldMutation(),
    onSuccess: () => {
      toast.success(`${name} is excluded from automated maintenance`);
      setOpen(false);
      setReason('');
      onChanged();
    },
    onError: (e) => toast.error(apiErrorMessage(e, 'Could not place the hold')),
  });
  const release = useMutation({
    ...fleetMaintenanceReleaseMutation(),
    onSuccess: () => {
      toast.success(`${name} is back in automated maintenance`);
      onChanged();
    },
    onError: (e) => toast.error(apiErrorMessage(e, 'Could not release the hold')),
  });

  if (heldAt) {
    return (
      <Button
        variant="outline"
        size="sm"
        disabled={release.isPending}
        title="The next maintenance window that covers this host includes it again"
        onClick={() => release.mutate({ path: { id } })}
      >
        <IconLockOpen className="size-4" />
        Release hold
      </Button>
    );
  }
  return (
    <>
      <Button
        variant="outline"
        size="sm"
        title="Exclude this host from every maintenance window"
        onClick={() => setOpen(true)}
      >
        <IconLock className="size-4" />
        Hold
      </Button>
      <Dialog
        open={open}
        onOpenChange={(o) => {
          setOpen(o);
          if (!o) setReason('');
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Hold {name} from maintenance</DialogTitle>
            <DialogDescription>
              Every maintenance window skips this host until the hold is released, and other nodes'
              guests are never drained onto it. A node already mid-upgrade is allowed to finish. You
              can still upgrade it by hand.
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-2">
            <Label htmlFor={`hold-reason-${id}`}>Reason</Label>
            <Input
              id={`hold-reason-${id}`}
              placeholder="e.g. carries the edge firewalls"
              maxLength={500}
              value={reason}
              onChange={(e) => setReason(e.target.value)}
            />
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setOpen(false)}>
              Cancel
            </Button>
            <Button
              disabled={hold.isPending || reason.trim() === ''}
              onClick={() => hold.mutate({ path: { id }, body: { reason: reason.trim() } })}
            >
              Place hold
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
