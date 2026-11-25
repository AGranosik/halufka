import { QueryClient } from '@tanstack/react-query';
import { ApiRequestError } from '../api/client';

const NETWORK_RETRIES = 2;

/**
 * Only a network failure is retried (twice). An answer from the API (401, 403, 404, 429 ...)
 * is final: repeating the same request gives the same answer.
 */
export function shouldRetry(failureCount: number, error: unknown): boolean {
  return error instanceof ApiRequestError && error.apiError.kind === 'network' && failureCount < NETWORK_RETRIES;
}

export function createQueryClient(): QueryClient {
  return new QueryClient({ defaultOptions: { queries: { retry: shouldRetry } } });
}
