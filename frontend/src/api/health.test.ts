import { afterEach, describe, expect, it, vi } from 'vitest';
import { HEALTH_TIMEOUT_MS, checkHealth } from './health';
import {
  hangingBodyFetch,
  jsonResponse,
  okResponse,
  pendingFetch,
  stubFetch,
  textResponse,
  type Pending,
} from '../test/fetch';

afterEach(() => {
  vi.useRealTimers();
});

describe('checkHealth', () => {
  it('returns ok for 200 {status: ok, db: ok} and ignores unknown fields', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { status: 'ok', db: 'ok', extra: 1 })));
    await expect(checkHealth()).resolves.toEqual({ kind: 'ok', data: { status: 'ok', db: 'ok' } });
  });

  it('sends exactly a plain GET with a signal: no headers, body, cache or credentials', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(okResponse()));
    await checkHealth();
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/v1/health');
    const init = fetchMock.mock.calls[0]?.[1];
    expect(Object.keys(init ?? {}).sort()).toEqual(['method', 'signal']);
    expect(init?.method).toBe('GET');
    expect(init?.signal).toBeInstanceOf(AbortSignal);
  });

  it.each([
    ['', '/api/v1/health'],
    ['https://x.test', 'https://x.test/api/v1/health'],
    ['https://x.test/', 'https://x.test/api/v1/health'],
    ['https://x.test///', 'https://x.test/api/v1/health'],
  ])('builds the URL from VITE_API_BASE_URL=%j', async (base, url) => {
    vi.stubEnv('VITE_API_BASE_URL', base);
    const fetchMock = stubFetch(() => Promise.resolve(okResponse()));
    await checkHealth();
    expect(fetchMock.mock.calls[0]?.[0]).toBe(url);
  });

  it('maps a 503 db_unavailable envelope to an error with code, status, message and requestId', async () => {
    stubFetch(() =>
      Promise.resolve(
        jsonResponse(503, { error: { code: 'db_unavailable', message: 'database down', requestId: 'req-1' } }),
      ),
    );
    await expect(checkHealth()).resolves.toEqual({
      kind: 'error',
      code: 'db_unavailable',
      message: 'database down',
      requestId: 'req-1',
      status: 503,
    });
  });

  it.each([
    [500, 'internal'],
    [404, 'not_found'],
    [405, 'method_not_allowed'],
  ])('passes the envelope code of a %i response through (%s)', async (status, code) => {
    stubFetch(() => Promise.resolve(jsonResponse(status, { error: { code, message: 'm', requestId: 'r' } })));
    await expect(checkHealth()).resolves.toMatchObject({ kind: 'error', code, status, requestId: 'r' });
  });

  it('accepts an envelope without requestId', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(500, { error: { code: 'internal', message: 'm' } })));
    await expect(checkHealth()).resolves.toEqual({ kind: 'error', code: 'internal', message: 'm', status: 500 });
  });

  it.each([
    ['502 HTML', () => textResponse(502, '<html>Bad Gateway</html>'), 502],
    ['200 HTML', () => textResponse(200, '<html></html>'), 200],
    ['200 without db', () => jsonResponse(200, { status: 'ok' }), 200],
    ['200 with db down', () => jsonResponse(200, { status: 'ok', db: 'down' }), 200],
    ['200 null', () => jsonResponse(200, null), 200],
    ['200 array', () => jsonResponse(200, [{ status: 'ok', db: 'ok' }]), 200],
    ['204', () => new Response(null, { status: 204 }), 204],
    ['200 invalid JSON', () => new Response('{nope', { status: 200 }), 200],
    ['503 non-envelope JSON', () => jsonResponse(503, { message: 'unavailable' }), 503],
    ['503 envelope without code', () => jsonResponse(503, { error: { message: 'm' } }), 503],
    ['503 envelope with non-string message', () => jsonResponse(503, { error: { code: 'x', message: 5 } }), 503],
    ['200 error envelope', () => jsonResponse(200, { error: { code: 'x', message: 'm' } }), 200],
  ])('treats %s as bad_response', async (_name, makeResponse, status) => {
    stubFetch(() => Promise.resolve(makeResponse()));
    await expect(checkHealth()).resolves.toMatchObject({ kind: 'error', code: 'bad_response', status });
  });

  it('classifies a rejected fetch as network, without a status', async () => {
    stubFetch(() => Promise.reject(new TypeError('Failed to fetch')));
    const result = await checkHealth();
    expect(result).toMatchObject({ kind: 'error', code: 'network' });
    expect(result).not.toHaveProperty('status');
  });

  it('times out after 30 s: pending at 29_999 ms, timeout at 30_000 ms, request aborted', async () => {
    vi.useFakeTimers();
    const calls: Pending[] = [];
    stubFetch(pendingFetch(calls));
    let settled = false;
    const promise = checkHealth().then((result) => {
      settled = true;
      return result;
    });
    await vi.advanceTimersByTimeAsync(HEALTH_TIMEOUT_MS - 1);
    expect(settled).toBe(false);
    await vi.advanceTimersByTimeAsync(1);
    expect(settled).toBe(true);
    await expect(promise).resolves.toMatchObject({ kind: 'error', code: 'timeout' });
    expect(calls[0]?.signal?.aborted).toBe(true);
    expect(vi.getTimerCount()).toBe(0);
  });

  it('times out while the response body is still being read', async () => {
    vi.useFakeTimers();
    stubFetch(hangingBodyFetch());
    const promise = checkHealth();
    await vi.advanceTimersByTimeAsync(HEALTH_TIMEOUT_MS);
    await expect(promise).resolves.toMatchObject({ kind: 'error', code: 'timeout' });
    expect(vi.getTimerCount()).toBe(0);
  });

  it('rejects when the caller aborts, clears the timer and removes its abort listener', async () => {
    vi.useFakeTimers();
    const calls: Pending[] = [];
    stubFetch(pendingFetch(calls));
    const caller = new AbortController();
    const removeSpy = vi.spyOn(caller.signal, 'removeEventListener');
    const outcome = expect(checkHealth({ signal: caller.signal })).rejects.toMatchObject({ name: 'AbortError' });
    await vi.advanceTimersByTimeAsync(1_000);
    caller.abort();
    await outcome;
    expect(calls[0]?.signal?.aborted).toBe(true);
    expect(vi.getTimerCount()).toBe(0);
    expect(removeSpy.mock.calls.map(([type]) => type)).toContain('abort');
  });

  it('rejects when the caller aborts while the body is being read', async () => {
    vi.useFakeTimers();
    stubFetch(hangingBodyFetch());
    const caller = new AbortController();
    const outcome = expect(checkHealth({ signal: caller.signal })).rejects.toMatchObject({ name: 'AbortError' });
    await vi.advanceTimersByTimeAsync(10);
    caller.abort();
    await outcome;
    expect(vi.getTimerCount()).toBe(0);
  });

  it('rejects at once when the caller signal is already aborted', async () => {
    const calls: Pending[] = [];
    stubFetch(pendingFetch(calls));
    const caller = new AbortController();
    caller.abort();
    await expect(checkHealth({ signal: caller.signal })).rejects.toMatchObject({ name: 'AbortError' });
  });

  it('clears the timer and removes the listener after a successful call', async () => {
    vi.useFakeTimers();
    stubFetch(() => Promise.resolve(okResponse()));
    const caller = new AbortController();
    const removeSpy = vi.spyOn(caller.signal, 'removeEventListener');
    await checkHealth({ signal: caller.signal });
    expect(vi.getTimerCount()).toBe(0);
    expect(removeSpy.mock.calls.map(([type]) => type)).toContain('abort');
  });
});
