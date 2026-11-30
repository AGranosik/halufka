import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate, type To } from 'react-router';
import type { SessionUser } from '../api/auth';
import { unwrap, type ApiResult } from '../api/client';
import { startSession } from '../session/session';
import { useRateLimitWindow } from './useRateLimitWindow';

/**
 * The request behind the login and register forms: send, start the session, go to `destination`
 * (the welcome page, or the join page of an invitation link). A 429 keeps its error until the
 * window ends, then clears itself.
 */
export function useSignIn<TInput>(
  request: (input: TInput) => Promise<ApiResult<SessionUser>>,
  destination: To,
) {
  const client = useQueryClient();
  const navigate = useNavigate();
  const mutation = useMutation<SessionUser, Error, TInput>({
    mutationFn: async (input) => unwrap(await request(input)),
    onSuccess: (user) => startSession(client, user),
    // The variables hold a password: do not keep them after the form is gone.
    gcTime: 0,
  });
  useRateLimitWindow(mutation.error, mutation.reset);

  const submit = (input: TInput, onFailure?: (error: Error) => void): void => {
    mutation.mutate(input, {
      onSuccess: () => void navigate(destination, { replace: true }),
      onError: onFailure,
    });
  };

  return {
    submit,
    error: mutation.error,
    /** True from the submit until the page is left; the form is inert meanwhile. */
    busy: mutation.isPending || mutation.isSuccess,
    reset: mutation.reset,
  };
}
