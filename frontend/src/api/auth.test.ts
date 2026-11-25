import { describe, expect, it } from 'vitest';
import { login, logout, me, register } from './auth';
import { jsonResponse, stubFetch } from '../test/fetch';

const USER = { id: 7, login: 'abcde', name: 'Ann', surname: 'Lee', isAdmin: false };

describe('auth API', () => {
  it('register posts the four fields and returns the signed-in user', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(201, { user: USER })));
    const input = { login: 'abcde', password: 'secret123', name: 'Ann', surname: 'Lee' };
    await expect(register(input)).resolves.toEqual({ ok: true, data: USER });
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/auth/register',
      expect.objectContaining({ method: 'POST', credentials: 'include', body: JSON.stringify(input) }),
    );
  });

  it('login posts login and password and returns the user', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(200, { user: { ...USER, isAdmin: true } })));
    await expect(login({ login: 'abcde', password: 'secret123' })).resolves.toEqual({
      ok: true,
      data: { ...USER, isAdmin: true },
    });
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/auth/login',
      expect.objectContaining({ method: 'POST', body: JSON.stringify({ login: 'abcde', password: 'secret123' }) }),
    );
  });

  it('login maps a 401 to an api error with the envelope message', async () => {
    stubFetch(() =>
      Promise.resolve(
        jsonResponse(401, {
          error: { code: 'invalid_credentials', message: 'The details you entered do not match.', requestId: 'r' },
        }),
      ),
    );
    await expect(login({ login: 'abcde', password: 'wrongpass' })).resolves.toEqual({
      ok: false,
      error: {
        kind: 'api',
        status: 401,
        code: 'invalid_credentials',
        message: 'The details you entered do not match.',
        requestId: 'r',
      },
    });
  });

  it('logout posts with no body and accepts 204', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(new Response(null, { status: 204 })));
    await expect(logout()).resolves.toEqual({ ok: true, data: undefined });
    const init = fetchMock.mock.calls[0]?.[1];
    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/v1/auth/logout');
    expect(init?.method).toBe('POST');
    expect(init).not.toHaveProperty('body');
  });

  it('me gets the current user', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(200, { user: USER })));
    await expect(me()).resolves.toEqual({ ok: true, data: USER });
    expect(fetchMock).toHaveBeenCalledWith('/api/v1/auth/me', expect.objectContaining({ method: 'GET' }));
  });

  it('me maps a missing session (401) to an api error', async () => {
    stubFetch(() =>
      Promise.resolve(jsonResponse(401, { error: { code: 'unauthorized', message: 'Log in.', requestId: 'r' } })),
    );
    await expect(me()).resolves.toMatchObject({ ok: false, error: { kind: 'api', status: 401 } });
  });

  it.each([
    ['no user field', {}],
    ['a user without an id', { user: { login: 'abcde', name: 'Ann', surname: 'Lee', isAdmin: false } }],
    ['a non-integer id', { user: { ...USER, id: 1.5 } }],
    ['isAdmin as a string', { user: { ...USER, isAdmin: 'yes' } }],
    ['a missing surname', { user: { id: 7, login: 'abcde', name: 'Ann', isAdmin: false } }],
    ['a null body', null],
  ])('rejects a 200 with %s as invalid_response', async (_name, body) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, body)));
    await expect(me()).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });
});
