import { useMutation } from '@tanstack/react-query';
import { startPasswordReset, type ResetLinkResult } from '../api/admin';
import { unwrap } from '../api/client';
import { isUserGone } from '../auth/failures';
import { useSessionCheckHold } from '../session/sessionCheckHold';
import { useReloadUser } from './queries';

export type StartResetState =
  | { phase: 'idle' }
  | { phase: 'creating' }
  | { phase: 'failed' }
  | { phase: 'ready'; resetLink: string };

/**
 * Starting (or replacing) a reset. The link exists only in this hook's state: it is shown once
 * and is gone when the view is left (REQ-021). `own` is a reset of the admin's own account,
 * which ends the session that shows the link (REQ-068).
 */
export function useStartReset(userId: number, own: boolean) {
  const reload = useReloadUser(userId);
  const sessionCheck = useSessionCheckHold();
  const mutation = useMutation<ResetLinkResult, Error>({
    mutationFn: async () => {
      // From here on, no check may run that the admin did not ask for.
      if (own) await sessionCheck.hold();
      return unwrap(await startPasswordReset(userId));
    },
    onError: (error) => {
      sessionCheck.release();
      // REQ-045: nothing is shown for a user deleted in the meantime; the view is read again.
      if (isUserGone(error)) reload();
    },
    gcTime: 0,
  });

  function state(): StartResetState {
    if (mutation.isPending) return { phase: 'creating' };
    if (mutation.isSuccess) return { phase: 'ready', resetLink: mutation.data.resetLink };
    if (mutation.isError && !isUserGone(mutation.error)) return { phase: 'failed' };
    return { phase: 'idle' };
  }

  return {
    state: state(),
    start: (): void => mutation.mutate(),
    /** Leaves the link panel. */
    close: (): void => {
      sessionCheck.release();
      mutation.reset();
    },
  };
}
