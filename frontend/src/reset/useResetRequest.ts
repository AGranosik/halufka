import { useMutation } from '@tanstack/react-query';
import { unwrap, type ApiResult } from '../api/client';
import { useRateLimitWindow } from '../auth/useRateLimitWindow';

/**
 * The request behind one step of the reset page. A 429 keeps its error until the window ends,
 * then clears itself (REQ-076).
 */
export function useResetRequest<TInput>(request: (input: TInput) => Promise<ApiResult<void>>) {
  const mutation = useMutation<void, Error, TInput>({
    mutationFn: async (input) => unwrap(await request(input)),
    // The variables hold the token and a password: do not keep them after the step is gone.
    gcTime: 0,
  });
  useRateLimitWindow(mutation.error, mutation.reset);

  return {
    submit: mutation.mutate,
    error: mutation.error,
    /** True from the submit until the step is left; the form is inert meanwhile. */
    busy: mutation.isPending || mutation.isSuccess,
    reset: mutation.reset,
  };
}
