import { describe, expect, it } from 'vitest';
import { cancelPasswordReset, deleteUser, getUser, listUsers, startPasswordReset } from './admin';
import { jsonResponse, stubFetch } from '../test/fetch';

const SUMMARY = { id: 1, login: 'abcde', name: 'Ann', surname: 'Lee', status: 'active' };
const DETAIL = { ...SUMMARY, id: 42, status: 'deleted', registeredAt: '2026-03-01T10:00:00Z' };

describe('admin API', () => {
  it('listUsers gets every user, deleted ones included', async () => {
    const fetchMock = stubFetch(() =>
      Promise.resolve(jsonResponse(200, { users: [SUMMARY, { ...SUMMARY, id: 2, status: 'deleted' }] })),
    );
    await expect(listUsers()).resolves.toEqual({
      ok: true,
      data: [SUMMARY, { ...SUMMARY, id: 2, status: 'deleted' }],
    });
    expect(fetchMock).toHaveBeenCalledWith('/api/v1/admin/users', expect.objectContaining({ method: 'GET' }));
  });

  it('listUsers rejects an unknown status', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { users: [{ ...SUMMARY, status: 'disabled' }] })));
    await expect(listUsers()).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });

  it('listUsers rejects a body without the users array', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { items: [] })));
    await expect(listUsers()).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });

  it.each([
    ['a list item that is not an object', [null]],
    ['a list item with an id of 0', [{ ...SUMMARY, id: 0 }]],
    ['a list item with a numeric login', [{ ...SUMMARY, login: 5 }]],
  ])('listUsers rejects %s', async (_name, users) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { users })));
    await expect(listUsers()).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });

  it.each([
    ['no user field', {}],
    ['a user that is a string', { user: 'Ann' }],
    ['a user with no registration date', { user: SUMMARY }],
    ['a null body', null],
  ])('getUser rejects a body with %s', async (_name, body) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, body)));
    await expect(getUser(42)).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });

  it('getUser gets one user by id with the registration date', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(200, { user: DETAIL })));
    await expect(getUser(42)).resolves.toEqual({ ok: true, data: DETAIL });
    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/v1/admin/users/42');
  });

  it.each([true, false])('getUser keeps resetOpen %s when the API sends it (REQ-069)', async (resetOpen) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { user: { ...DETAIL, resetOpen } })));
    await expect(getUser(42)).resolves.toEqual({ ok: true, data: { ...DETAIL, resetOpen } });
  });

  it('getUser rejects a resetOpen that is not a boolean', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { user: { ...DETAIL, resetOpen: 'yes' } })));
    await expect(getUser(42)).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });

  it('getUser rejects a body with a registration date that is not a date', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { user: { ...DETAIL, registeredAt: 'yesterday' } })));
    await expect(getUser(42)).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });

  it('getUser maps a 403 to an api error', async () => {
    stubFetch(() =>
      Promise.resolve(jsonResponse(403, { error: { code: 'forbidden', message: 'Admins only.', requestId: 'r' } })),
    );
    await expect(getUser(42)).resolves.toMatchObject({ ok: false, error: { kind: 'api', status: 403 } });
  });

  it('startPasswordReset posts to the user reset route and returns the one-time link', async () => {
    const fetchMock = stubFetch(() =>
      Promise.resolve(jsonResponse(201, { resetLink: 'https://localhost:3443/reset#k3Ff9' })),
    );
    await expect(startPasswordReset(42)).resolves.toEqual({
      ok: true,
      data: { resetLink: 'https://localhost:3443/reset#k3Ff9' },
    });
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/admin/users/42/password-reset',
      expect.objectContaining({ method: 'POST' }),
    );
    expect(fetchMock.mock.calls[0]?.[1]).not.toHaveProperty('body');
  });

  it.each([
    ['an empty link', { resetLink: '' }],
    ['no link field', {}],
    ['a link that is not a string', { resetLink: 12 }],
  ])('startPasswordReset rejects %s', async (_name, body) => {
    stubFetch(() => Promise.resolve(jsonResponse(201, body)));
    await expect(startPasswordReset(42)).resolves.toEqual({
      ok: false,
      error: { kind: 'invalid_response', status: 201 },
    });
  });

  it('cancelPasswordReset deletes the open reset of the user', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(new Response(null, { status: 204 })));
    await expect(cancelPasswordReset(42)).resolves.toEqual({ ok: true, data: undefined });
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/admin/users/42/password-reset',
      expect.objectContaining({ method: 'DELETE' }),
    );
  });

  it('cancelPasswordReset maps a 404 to an api error', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(404, { error: { code: 'not_found', message: 'm', requestId: 'r' } })));
    await expect(cancelPasswordReset(42)).resolves.toMatchObject({ ok: false, error: { kind: 'api', status: 404 } });
  });

  it('deleteUser deletes the user by id', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(new Response(null, { status: 204 })));
    await expect(deleteUser(42)).resolves.toEqual({ ok: true, data: undefined });
    expect(fetchMock).toHaveBeenCalledWith('/api/v1/admin/users/42', expect.objectContaining({ method: 'DELETE' }));
  });

  it('deleteUser maps a refused self-delete (403) to an api error', async () => {
    stubFetch(() =>
      Promise.resolve(jsonResponse(403, { error: { code: 'forbidden', message: 'No.', requestId: 'r' } })),
    );
    await expect(deleteUser(1)).resolves.toMatchObject({ ok: false, error: { kind: 'api', status: 403 } });
  });
});
