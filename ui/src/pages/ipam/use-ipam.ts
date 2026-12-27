import { useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';

import { apiErrorMessage } from '@/pages/fleet/api-error';
import { ipamNetworksListQueryKey } from '@/sdk/@tanstack/react-query.gen';

/** What every IP address or DHCP change does when it lands: say so, refresh, and close. */
export function useIpamChange() {
  const queryClient = useQueryClient();
  return (done: string, failed: string, after?: () => void) => ({
    onSuccess: () => {
      toast.success(done);
      void queryClient.invalidateQueries({ queryKey: ipamNetworksListQueryKey() });
      after?.();
    },
    onError: (e: unknown) => {
      toast.error(apiErrorMessage(e, failed));
    },
  });
}
