import { useIsMutating, useMutation, useQueryClient } from '@tanstack/react-query';
import { isSessionRefusal, logOut } from './session';

const LOGOUT_KEY = ['logout'] as const;

/**
 * The header's logout. On success the session guard shows the login screen; nothing is
 * navigated from here.
 */
export function useLogout() {
  const client = useQueryClient();
  const mutation = useMutation<void, Error>({
    mutationKey: LOGOUT_KEY,
    mutationFn: () => logOut(client),
    gcTime: 0,
  });
  // Counted over the whole client: the person may change page while the answer is awaited.
  const busy = useIsMutating({ mutationKey: LOGOUT_KEY }) > 0;

  return {
    start: (): void => mutation.mutate(),
    busy,
    /** A 401 is not a failure to show: the session is over, and the login screen says so. */
    failed: mutation.isError && !isSessionRefusal(mutation.error),
  };
}
