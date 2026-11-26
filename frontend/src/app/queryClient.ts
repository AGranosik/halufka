import { MutationCache, QueryCache, QueryClient } from '@tanstack/react-query';
import { ApiRequestError } from '../api/client';
import { endSession, isSessionRefusal } from '../session/session';

const NETWORK_RETRIES = 2;

/**
 * Only a network failure is retried (twice). An answer from the API (401, 403, 404, 429 ...)
 * is final: repeating the same request gives the same answer.
 */
export function shouldRetry(failureCount: number, error: unknown): boolean {
  return error instanceof ApiRequestError && error.apiError.kind === 'network' && failureCount < NETWORK_RETRIES;
}

export function createQueryClient(): QueryClient {
  // Any request, from any screen, that finds the session gone ends it here.
  const onError = (error: unknown): void => {
    if (isSessionRefusal(error)) void endSession(client);
  };
  const client = new QueryClient({
    queryCache: new QueryCache({ onError }),
    mutationCache: new MutationCache({ onError }),
    defaultOptions: {
      // 'always': offline must end in the network error state, not in a paused, busy one.
      queries: { retry: shouldRetry, networkMode: 'always' },
      mutations: { networkMode: 'always' },
    },
  });
  return client;
}
