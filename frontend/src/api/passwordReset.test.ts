import { describe, expect, it } from 'vitest';
import { checkPasswordReset, completePasswordReset } from './passwordReset';
import { jsonResponse, stubFetch } from '../test/fetch';

const TOKEN = 'k3Ff9_reset-token-value';
const IDENTITY = { login: 'abcde', name: 'Ann', surname: 'Lee' };

describe('password reset API', () => {
  it('check posts the token with the identity in the body, never in the path', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(new Response(null, { status: 204 })));
    await expect(checkPasswordReset({ token: TOKEN, ...IDENTITY })).resolves.toEqual({
      ok: true,
      data: undefined,
    });
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/password-resets/check',
      expect.objectContaining({
        method: 'POST',
        credentials: 'include',
        body: JSON.stringify({ token: TOKEN, ...IDENTITY }),
      }),
    );
    const url = fetchMock.mock.calls[0]?.[0] ?? '';
    expect(url).not.toContain(TOKEN);
  });

  it('check maps a refused link (404) to an api error', async () => {
    stubFetch(() =>
      Promise.resolve(jsonResponse(404, { error: { code: 'not_found', message: 'No such link.', requestId: 'r' } })),
    );
    await expect(checkPasswordReset({ token: TOKEN, ...IDENTITY })).resolves.toEqual({
      ok: false,
      error: { kind: 'api', status: 404, code: 'not_found', message: 'No such link.', requestId: 'r' },
    });
  });

  it('check maps a failed identity match (401) to an api error', async () => {
    stubFetch(() =>
      Promise.resolve(
        jsonResponse(401, {
          error: { code: 'invalid_credentials', message: 'The details you entered do not match.', requestId: 'r' },
        }),
      ),
    );
    await expect(checkPasswordReset({ token: TOKEN, ...IDENTITY })).resolves.toMatchObject({
      ok: false,
      error: { kind: 'api', status: 401 },
    });
  });

  it('complete posts the token, the new password and the identity in the body', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(new Response(null, { status: 204 })));
    const input = { token: TOKEN, password: 'newsecret1', ...IDENTITY };
    await expect(completePasswordReset(input)).resolves.toEqual({ ok: true, data: undefined });
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/password-resets/complete',
      expect.objectContaining({ method: 'POST', credentials: 'include', body: JSON.stringify(input) }),
    );
    expect(fetchMock.mock.calls[0]?.[0]).not.toContain(TOKEN);
  });

  it('complete reports a network failure as a network error', async () => {
    stubFetch(() => Promise.reject(new TypeError('Failed to fetch')));
    await expect(
      completePasswordReset({ token: TOKEN, password: 'newsecret1', ...IDENTITY }),
    ).resolves.toEqual({ ok: false, error: { kind: 'network' } });
  });
});
