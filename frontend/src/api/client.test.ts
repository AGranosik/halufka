import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApiRequestError, requestJson, requestNoContent, unwrap } from './client';
import { isRecord } from './guards';
import { jsonResponse, stubFetch, textResponse } from '../test/fetch';

const decodeOk = (value: unknown): { ok: true } | undefined =>
  isRecord(value) && value.ok === true ? { ok: true } : undefined;

const ENVELOPE = { error: { code: 'validation', message: 'Bad input.', requestId: 'req-1' } };

afterEach(() => {
  vi.useRealTimers();
});

describe('request shape', () => {
  it('sends a JSON body with credentials included and no headers', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(200, { ok: true })));
    await requestJson('POST', '/api/v1/auth/login', decodeOk, { login: 'abcde', password: 'secret123' });
    expect(fetchMock).toHaveBeenCalledTimes(1);
    const [url, init] = fetchMock.mock.calls[0] ?? [];
    expect(url).toBe('/api/v1/auth/login');
    expect(Object.keys(init ?? {}).sort()).toEqual(['body', 'credentials', 'method']);
    expect(init?.method).toBe('POST');
    expect(init?.credentials).toBe('include');
    expect(init?.body).toBe(JSON.stringify({ login: 'abcde', password: 'secret123' }));
  });

  it('sends no body and no headers for a GET', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(200, { ok: true })));
    await requestJson('GET', '/api/v1/auth/me', decodeOk);
    const init = fetchMock.mock.calls[0]?.[1];
    expect(Object.keys(init ?? {}).sort()).toEqual(['credentials', 'method']);
    expect(init?.credentials).toBe('include');
  });

  it.each([
    ['', '/api/v1/x'],
    ['https://api.test', 'https://api.test/api/v1/x'],
    ['https://api.test/', 'https://api.test/api/v1/x'],
    ['https://api.test///', 'https://api.test/api/v1/x'],
  ])('prefixes the path with VITE_API_BASE_URL=%j', async (base, url) => {
    vi.stubEnv('VITE_API_BASE_URL', base);
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(200, { ok: true })));
    await requestJson('GET', '/api/v1/x', decodeOk);
    expect(fetchMock.mock.calls[0]?.[0]).toBe(url);
  });
});

describe('successful responses', () => {
  it('returns the decoded data for a 2xx JSON body', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(201, { ok: true, extra: 'ignored' })));
    await expect(requestJson('POST', '/api/v1/x', decodeOk, {})).resolves.toEqual({
      ok: true,
      data: { ok: true },
    });
  });

  it('returns invalid_response when a 2xx body fails the guard', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { ok: false })));
    await expect(requestJson('GET', '/api/v1/x', decodeOk)).resolves.toEqual({
      ok: false,
      error: { kind: 'invalid_response', status: 200 },
    });
  });

  it('returns invalid_response for a 2xx body that is not JSON', async () => {
    stubFetch(() => Promise.resolve(textResponse(200, '<html>oops</html>')));
    await expect(requestJson('GET', '/api/v1/x', decodeOk)).resolves.toEqual({
      ok: false,
      error: { kind: 'invalid_response', status: 200 },
    });
  });

  it('returns ok with no data for an empty 2xx response from requestNoContent', async () => {
    stubFetch(() => Promise.resolve(new Response(null, { status: 204 })));
    await expect(requestNoContent('DELETE', '/api/v1/x')).resolves.toEqual({ ok: true, data: undefined });
  });

  it('sends a body with requestNoContent when one is given', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(new Response(null, { status: 204 })));
    await requestNoContent('POST', '/api/v1/x', { a: 1 });
    expect(fetchMock.mock.calls[0]?.[1]?.body).toBe('{"a":1}');
  });
});

describe('error responses', () => {
  it.each([400, 401, 403, 404, 409, 500])('maps a %i envelope to an api error', async (status) => {
    stubFetch(() => Promise.resolve(jsonResponse(status, ENVELOPE)));
    await expect(requestJson('POST', '/api/v1/x', decodeOk, {})).resolves.toEqual({
      ok: false,
      error: { kind: 'api', status, code: 'validation', message: 'Bad input.', requestId: 'req-1' },
    });
  });

  it('keeps Retry-After seconds on a 429 and the envelope request id', async () => {
    stubFetch(() =>
      Promise.resolve(
        new Response(JSON.stringify({ error: { code: 'rate_limited', message: 'Slow down.', requestId: 'r9' } }), {
          status: 429,
          headers: { 'Content-Type': 'application/json', 'Retry-After': '900' },
        }),
      ),
    );
    await expect(requestJson('POST', '/api/v1/auth/login', decodeOk, {})).resolves.toEqual({
      ok: false,
      error: { kind: 'rate_limited', status: 429, retryAfterSeconds: 900, requestId: 'r9' },
    });
  });

  it('reads a Retry-After HTTP date relative to the current time', async () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date('2026-01-01T00:00:00Z'));
    stubFetch(() =>
      Promise.resolve(
        new Response('{}', {
          status: 429,
          headers: { 'Retry-After': new Date('2026-01-01T00:02:00Z').toUTCString() },
        }),
      ),
    );
    await expect(requestJson('GET', '/api/v1/x', decodeOk)).resolves.toEqual({
      ok: false,
      error: { kind: 'rate_limited', status: 429, retryAfterSeconds: 120, requestId: null },
    });
  });

  it.each([
    ['no Retry-After header', null],
    ['a value that is neither seconds nor a date', 'soon'],
  ])('gives retryAfterSeconds null for %s', async (_name, header) => {
    stubFetch(() =>
      Promise.resolve(
        new Response(null, {
          status: 429,
          headers: header === null ? {} : { 'Retry-After': header },
        }),
      ),
    );
    await expect(requestJson('GET', '/api/v1/x', decodeOk)).resolves.toMatchObject({
      ok: false,
      error: { kind: 'rate_limited', retryAfterSeconds: null },
    });
  });

  it('treats a 429 with a non-envelope body as rate_limited without a request id', async () => {
    stubFetch(() => Promise.resolve(textResponse(429, 'Too many')));
    await expect(requestJson('GET', '/api/v1/x', decodeOk)).resolves.toEqual({
      ok: false,
      error: { kind: 'rate_limited', status: 429, retryAfterSeconds: null, requestId: null },
    });
  });

  it('treats an HTML 502 as a generic unexpected error', async () => {
    stubFetch(() => Promise.resolve(textResponse(502, '<html>Bad Gateway</html>')));
    await expect(requestJson('GET', '/api/v1/x', decodeOk)).resolves.toEqual({
      ok: false,
      error: { kind: 'unexpected', status: 502 },
    });
  });

  it.each([
    ['a JSON body without the envelope', { message: 'nope' }],
    ['an envelope without requestId', { error: { code: 'x', message: 'm' } }],
    ['an envelope with a non-string code', { error: { code: 5, message: 'm', requestId: 'r' } }],
    ['an envelope that is an array', { error: [] }],
  ])('treats %s as unexpected', async (_name, body) => {
    stubFetch(() => Promise.resolve(jsonResponse(500, body)));
    await expect(requestJson('GET', '/api/v1/x', decodeOk)).resolves.toEqual({
      ok: false,
      error: { kind: 'unexpected', status: 500 },
    });
  });

  it('classifies a rejected fetch as a network error', async () => {
    stubFetch(() => Promise.reject(new TypeError('Failed to fetch')));
    const result = await requestJson('GET', '/api/v1/x', decodeOk);
    expect(result).toEqual({ ok: false, error: { kind: 'network' } });
  });

  it('classifies a rejected fetch as a network error for requestNoContent too', async () => {
    stubFetch(() => Promise.reject(new TypeError('Failed to fetch')));
    await expect(requestNoContent('DELETE', '/api/v1/x')).resolves.toEqual({
      ok: false,
      error: { kind: 'network' },
    });
  });
});

describe('unwrap', () => {
  it('returns the data of a successful result', () => {
    expect(unwrap({ ok: true, data: 3 })).toBe(3);
  });

  it('throws an ApiRequestError that carries the api error', () => {
    const thrown = (() => {
      try {
        unwrap({ ok: false, error: { kind: 'network' } });
      } catch (err: unknown) {
        return err;
      }
      return undefined;
    })();
    expect(thrown).toBeInstanceOf(ApiRequestError);
    expect(thrown).toMatchObject({ apiError: { kind: 'network' } });
  });
});
