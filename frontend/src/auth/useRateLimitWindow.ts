import { useEffect } from 'react';
import { ApiRequestError } from '../api/client';

/** The rate-limit window (REQ-027), used when a 429 carries no readable Retry-After. */
const FULL_WINDOW_SECONDS = 15 * 60;

/** Calls `onWindowEnd` once the window of a 429 answer is over (REQ-076). */
export function useRateLimitWindow(error: Error | null, onWindowEnd: () => void): void {
  useEffect(() => {
    if (!(error instanceof ApiRequestError) || error.apiError.kind !== 'rate_limited') return;
    const seconds = Math.max(1, error.apiError.retryAfterSeconds ?? FULL_WINDOW_SECONDS);
    const timer = setTimeout(onWindowEnd, seconds * 1000);
    return () => clearTimeout(timer);
  }, [error, onWindowEnd]);
}
