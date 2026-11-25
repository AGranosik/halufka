import { describe, expect, it } from 'vitest';
import { ApiRequestError } from '../api/client';
import { createQueryClient, shouldRetry } from './queryClient';

const networkError = new ApiRequestError({ kind: 'network' });
const apiError = new ApiRequestError({
  kind: 'api',
  status: 401,
  code: 'unauthorized',
  message: 'Log in.',
  requestId: 'r',
});

describe('shouldRetry', () => {
  it('retries a network failure while fewer than 2 retries have been made', () => {
    expect(shouldRetry(0, networkError)).toBe(true);
    expect(shouldRetry(1, networkError)).toBe(true);
    expect(shouldRetry(2, networkError)).toBe(false);
  });

  it('never retries an api error (a 401 or 403 does not change on retry)', () => {
    expect(shouldRetry(0, apiError)).toBe(false);
  });

  it('never retries an unknown error', () => {
    expect(shouldRetry(0, new Error('boom'))).toBe(false);
    expect(shouldRetry(0, 'boom')).toBe(false);
  });
});

describe('createQueryClient', () => {
  it('uses shouldRetry as the default query retry policy', () => {
    expect(createQueryClient().getDefaultOptions().queries?.retry).toBe(shouldRetry);
  });

  it('returns a new client on each call', () => {
    expect(createQueryClient()).not.toBe(createQueryClient());
  });
});
