import { useMutation, useQueryClient } from '@tanstack/react-query';
import { cancelPasswordReset, type AdminUserDetail } from '../api/admin';
import { unwrap } from '../api/client';
import { isUserGone } from '../auth/failures';
import { adminUserKey, useReloadUser } from './queries';

/** Cancels the open reset (REQ-047), then reads the user again. */
export function useCancelReset(userId: number, onCancelled: () => void) {
  const client = useQueryClient();
  const reload = useReloadUser(userId);
  const mutation = useMutation<void, Error>({
    mutationFn: async () => unwrap(await cancelPasswordReset(userId)),
    onError: (error) => {
      if (isUserGone(error)) reload();
    },
    gcTime: 0,
  });

  return {
    cancel: (): void =>
      mutation.mutate(undefined, {
        onSuccess: () => {
          // Known at once; the reload below brings anything else that changed.
          client.setQueryData<AdminUserDetail>(adminUserKey(userId), (user) => user && { ...user, resetOpen: false });
          reload();
          onCancelled();
        },
      }),
    busy: mutation.isPending,
    failed: mutation.isError && !isUserGone(mutation.error),
    reset: mutation.reset,
  };
}
