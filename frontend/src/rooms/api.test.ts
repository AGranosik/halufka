import { describe, expect, it } from 'vitest';
import type { ApiResult } from '../api/client';
import { jsonResponse, stubFetch } from '../test/fetch';
import {
  checkInvitation,
  createInvitation,
  createRoom,
  deleteRoom,
  getRoom,
  joinInvitation,
  leaveRoom,
  listRooms,
  removeMember,
  renameRoom,
  revokeInvitation,
} from './api';

const ROOM_ID = 3;
const USER_ID = 7;
const TOKEN = 'token-value';
const EXPIRES = '2026-12-07T10:00:00Z';

const ROOM = { id: 3, name: 'Book club', role: 'creator', memberCount: 2 };
const CREATOR = { userId: 1, login: 'peter.h', name: 'Peter', surname: 'Hall', role: 'creator' };
const MEMBER = { userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', role: 'member' };
const CREATOR_DETAIL = {
  id: 3,
  name: 'Book club',
  role: 'creator',
  members: [CREATOR, MEMBER],
  invitation: { active: true, expiresAt: EXPIRES },
};
const MEMBER_DETAIL = { id: 3, name: 'Book club', role: 'member', members: [CREATOR, MEMBER] };

const ENVELOPE = { error: { code: 'not_found', message: 'Not found.', requestId: 'req-9' } };

const noContent = (): Response => new Response(null, { status: 204 });

type Endpoint = {
  label: string;
  run: () => Promise<ApiResult<unknown>>;
  method: string;
  url: string;
  body?: unknown;
  /** A valid 2xx answer. */
  success: () => Response;
  /** A 2xx answer whose body the decoder must refuse. Absent for endpoints that answer 204. */
  wrongBody?: () => Response;
};

const ENDPOINTS: Endpoint[] = [
  {
    label: 'listRooms',
    run: () => listRooms(),
    method: 'GET',
    url: '/api/v1/rooms',
    success: () => jsonResponse(200, { rooms: [ROOM] }),
    wrongBody: () => jsonResponse(200, {}),
  },
  {
    label: 'createRoom',
    run: () => createRoom('Book club'),
    method: 'POST',
    url: '/api/v1/rooms',
    body: { name: 'Book club' },
    success: () => jsonResponse(201, ROOM),
    wrongBody: () => jsonResponse(201, { id: 3 }),
  },
  {
    label: 'getRoom',
    run: () => getRoom(ROOM_ID),
    method: 'GET',
    url: '/api/v1/rooms/3',
    success: () => jsonResponse(200, CREATOR_DETAIL),
    wrongBody: () => jsonResponse(200, { id: 3 }),
  },
  {
    label: 'renameRoom',
    run: () => renameRoom(ROOM_ID, 'Reading'),
    method: 'PATCH',
    url: '/api/v1/rooms/3',
    body: { name: 'Reading' },
    success: () => jsonResponse(200, ROOM),
    wrongBody: () => jsonResponse(200, { id: 3 }),
  },
  {
    label: 'deleteRoom',
    run: () => deleteRoom(ROOM_ID),
    method: 'DELETE',
    url: '/api/v1/rooms/3',
    success: noContent,
  },
  {
    label: 'leaveRoom',
    run: () => leaveRoom(ROOM_ID),
    method: 'POST',
    url: '/api/v1/rooms/3/leave',
    success: noContent,
  },
  {
    label: 'removeMember',
    run: () => removeMember(ROOM_ID, USER_ID),
    method: 'DELETE',
    url: '/api/v1/rooms/3/members/7',
    success: noContent,
  },
  {
    label: 'createInvitation',
    run: () => createInvitation(ROOM_ID),
    method: 'PUT',
    url: '/api/v1/rooms/3/invitation',
    success: () => jsonResponse(201, { url: 'https://localhost:3443#token-value', expiresAt: EXPIRES }),
    wrongBody: () => jsonResponse(201, { url: 'https://localhost:3443' }),
  },
  {
    label: 'revokeInvitation',
    run: () => revokeInvitation(ROOM_ID),
    method: 'DELETE',
    url: '/api/v1/rooms/3/invitation',
    success: noContent,
  },
  {
    label: 'checkInvitation',
    run: () => checkInvitation(TOKEN),
    method: 'POST',
    url: '/api/v1/invitations/check',
    body: { token: TOKEN },
    success: () => jsonResponse(200, { roomId: 3, roomName: 'Book club', isMember: false }),
    wrongBody: () => jsonResponse(200, { roomId: 3, roomName: 'Book club' }),
  },
  {
    label: 'joinInvitation',
    run: () => joinInvitation(TOKEN),
    method: 'POST',
    url: '/api/v1/invitations/join',
    body: { token: TOKEN },
    success: () => jsonResponse(200, { roomId: 3, roomName: 'Book club', joined: true }),
    wrongBody: () => jsonResponse(200, { roomId: 3, roomName: 'Book club', joined: 'yes' }),
  },
];

const NO_CONTENT_ENDPOINTS = ENDPOINTS.filter((endpoint) => endpoint.wrongBody === undefined);
const DECODED_ENDPOINTS = ENDPOINTS.flatMap((endpoint) =>
  endpoint.wrongBody === undefined ? [] : [{ label: endpoint.label, run: endpoint.run, wrongBody: endpoint.wrongBody }],
);

describe('rooms API: request shape (R1-R11)', () => {
  it.each(ENDPOINTS)('$label sends $method to $url with the body the spec asks for', async (endpoint) => {
    const fetchMock = stubFetch(() => Promise.resolve(endpoint.success()));
    await endpoint.run();
    expect(fetchMock).toHaveBeenCalledTimes(1);
    const [url, init] = fetchMock.mock.calls[0] ?? [];
    expect(url).toBe(endpoint.url);
    expect(init?.method).toBe(endpoint.method);
    expect(init?.body).toBe(endpoint.body === undefined ? undefined : JSON.stringify(endpoint.body));
  });

});

describe('rooms API: answers', () => {
  it.each(NO_CONTENT_ENDPOINTS)('$label returns ok with no data for a 204', async (endpoint) => {
    stubFetch(() => Promise.resolve(endpoint.success()));
    await expect(endpoint.run()).resolves.toEqual({ ok: true, data: undefined });
  });

  it.each(DECODED_ENDPOINTS)('$label rejects a 2xx body that is not its shape', async ({ run, wrongBody }) => {
    stubFetch(() => Promise.resolve(wrongBody()));
    await expect(run()).resolves.toMatchObject({ ok: false, error: { kind: 'invalid_response' } });
  });

  it.each(DECODED_ENDPOINTS)('$label rejects a 2xx body that is not an object', async ({ run }) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, 'not an object')));
    await expect(run()).resolves.toMatchObject({ ok: false, error: { kind: 'invalid_response' } });
  });

  it.each(ENDPOINTS)('$label maps an error envelope to an api error', async (endpoint) => {
    stubFetch(() => Promise.resolve(jsonResponse(404, ENVELOPE)));
    await expect(endpoint.run()).resolves.toEqual({
      ok: false,
      error: { kind: 'api', status: 404, code: 'not_found', message: 'Not found.', requestId: 'req-9' },
    });
  });

  it.each(ENDPOINTS)('$label reports a rejected fetch as a network error', async (endpoint) => {
    stubFetch(() => Promise.reject(new TypeError('Failed to fetch')));
    await expect(endpoint.run()).resolves.toEqual({ ok: false, error: { kind: 'network' } });
  });
});

describe('listRooms (R2)', () => {
  it('returns the rooms in the order the API sends them', async () => {
    const other = { id: 9, name: 'Chess', role: 'member', memberCount: 50 };
    stubFetch(() => Promise.resolve(jsonResponse(200, { rooms: [ROOM, other] })));
    await expect(listRooms()).resolves.toEqual({ ok: true, data: [ROOM, other] });
  });

  it('accepts an empty list', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { rooms: [] })));
    await expect(listRooms()).resolves.toEqual({ ok: true, data: [] });
  });

  it.each([
    ['an unknown role', { ...ROOM, role: 'owner' }],
    ['an id of 0', { ...ROOM, id: 0 }],
    ['a fractional id', { ...ROOM, id: 1.5 }],
    ['a negative member count', { ...ROOM, memberCount: -1 }],
    ['a fractional member count', { ...ROOM, memberCount: 1.5 }],
    ['an empty name', { ...ROOM, name: '' }],
    ['a name that is a number', { ...ROOM, name: 5 }],
    ['a room that is not an object', null],
  ])('rejects a room with %s', async (_name, room) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { rooms: [room] })));
    await expect(listRooms()).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });

  it('rejects a body without the rooms array', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { items: [] })));
    await expect(listRooms()).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });
});

describe('createRoom (R1)', () => {
  it('returns the new room as the creator with its member count', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(201, ROOM)));
    await expect(createRoom('Book club')).resolves.toEqual({ ok: true, data: ROOM });
  });

  it('maps the room limit to an api error with its code', async () => {
    stubFetch(() =>
      Promise.resolve(
        jsonResponse(409, { error: { code: 'room_limit_reached', message: 'Limit.', requestId: 'r1' } }),
      ),
    );
    await expect(createRoom('Book club')).resolves.toEqual({
      ok: false,
      error: { kind: 'api', status: 409, code: 'room_limit_reached', message: 'Limit.', requestId: 'r1' },
    });
  });
});

describe('getRoom (R3)', () => {
  it('returns the creator view with the invitation status and no link', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, CREATOR_DETAIL)));
    await expect(getRoom(ROOM_ID)).resolves.toEqual({ ok: true, data: CREATOR_DETAIL });
  });

  it('accepts a creator view with no active link (expiresAt null)', async () => {
    const body = { ...CREATOR_DETAIL, invitation: { active: false, expiresAt: null } };
    stubFetch(() => Promise.resolve(jsonResponse(200, body)));
    await expect(getRoom(ROOM_ID)).resolves.toEqual({ ok: true, data: body });
  });

  it('returns the member view with no invitation field at all', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, MEMBER_DETAIL)));
    const result = await getRoom(ROOM_ID);
    expect(result).toEqual({ ok: true, data: MEMBER_DETAIL });
    expect(result.ok && 'invitation' in result.data).toBe(false);
  });

  it('rejects a member view that carries an invitation field', async () => {
    const body = { ...MEMBER_DETAIL, invitation: { active: false, expiresAt: null } };
    stubFetch(() => Promise.resolve(jsonResponse(200, body)));
    await expect(getRoom(ROOM_ID)).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });

  it('rejects a creator view with no invitation field', async () => {
    const withoutInvitation = { id: 3, name: 'Book club', role: 'creator', members: [CREATOR, MEMBER] };
    stubFetch(() => Promise.resolve(jsonResponse(200, withoutInvitation)));
    await expect(getRoom(ROOM_ID)).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });

  it.each([
    ['an active flag that is not a boolean', { active: 'yes', expiresAt: EXPIRES }],
    ['an expiry that is not a timestamp', { active: true, expiresAt: 'next week' }],
    ['an expiry that is a number', { active: true, expiresAt: 1 }],
    ['an invitation that is not an object', 'none'],
  ])('rejects a creator view with %s', async (_name, invitation) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { ...CREATOR_DETAIL, invitation })));
    await expect(getRoom(ROOM_ID)).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });

  it.each([
    ['a members value that is not a list', { members: 'anna' }],
    ['a member that is not an object', { members: [null] }],
    ['a member with an unknown role', { members: [{ ...MEMBER, role: 'owner' }] }],
    [
      'a member with no login',
      { members: [{ userId: 7, name: 'Anna', surname: 'Kovacs', role: 'member' }] },
    ],
    ['a member with a non-positive user id', { members: [{ ...MEMBER, userId: -7 }] }],
    ['an unknown caller role', { role: 'guest' }],
  ])('rejects a room with %s', async (_name, change) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { ...MEMBER_DETAIL, ...change })));
    await expect(getRoom(ROOM_ID)).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });

  it('maps a room the caller is not in to not_found', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(404, ENVELOPE)));
    await expect(getRoom(ROOM_ID)).resolves.toMatchObject({ ok: false, error: { kind: 'api', code: 'not_found' } });
  });
});

describe('renameRoom (R4)', () => {
  it('returns the renamed room', async () => {
    const renamed = { ...ROOM, name: 'Reading' };
    stubFetch(() => Promise.resolve(jsonResponse(200, renamed)));
    await expect(renameRoom(ROOM_ID, 'Reading')).resolves.toEqual({ ok: true, data: renamed });
  });

  it('maps a refused name to validation_failed', async () => {
    stubFetch(() =>
      Promise.resolve(jsonResponse(400, { error: { code: 'validation_failed', message: 'Name.', requestId: 'r2' } })),
    );
    await expect(renameRoom(ROOM_ID, '')).resolves.toMatchObject({
      ok: false,
      error: { kind: 'api', status: 400, code: 'validation_failed' },
    });
  });
});

describe('invitation routes (R8-R11)', () => {
  it('createInvitation returns the link and its expiry time', async () => {
    const link = { url: 'https://localhost:3443#token-value', expiresAt: EXPIRES };
    stubFetch(() => Promise.resolve(jsonResponse(201, link)));
    await expect(createInvitation(ROOM_ID)).resolves.toEqual({ ok: true, data: link });
  });

  it.each([
    ['an empty url', { url: '', expiresAt: EXPIRES }],
    ['an expiry that is not a timestamp', { url: 'https://localhost:3443#x', expiresAt: 'soon' }],
  ])('createInvitation rejects %s', async (_name, body) => {
    stubFetch(() => Promise.resolve(jsonResponse(201, body)));
    await expect(createInvitation(ROOM_ID)).resolves.toEqual({
      ok: false,
      error: { kind: 'invalid_response', status: 201 },
    });
  });

  it('checkInvitation returns the room and whether the caller is already a member', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { roomId: 3, roomName: 'Book club', isMember: true })));
    await expect(checkInvitation(TOKEN)).resolves.toEqual({
      ok: true,
      data: { roomId: 3, roomName: 'Book club', isMember: true },
    });
  });

  it('checkInvitation passes the 429 of the join rate limit through with Retry-After', async () => {
    stubFetch(() =>
      Promise.resolve(
        new Response(JSON.stringify({ error: { code: 'rate_limited', message: 'Slow.', requestId: 'r3' } }), {
          status: 429,
          headers: { 'Content-Type': 'application/json', 'Retry-After': '900' },
        }),
      ),
    );
    await expect(checkInvitation(TOKEN)).resolves.toEqual({
      ok: false,
      error: { kind: 'rate_limited', status: 429, retryAfterSeconds: 900, requestId: 'r3' },
    });
  });

  it('checkInvitation maps a dead link to invitation_not_valid', async () => {
    stubFetch(() =>
      Promise.resolve(
        jsonResponse(404, { error: { code: 'invitation_not_valid', message: 'Link.', requestId: 'r4' } }),
      ),
    );
    await expect(checkInvitation(TOKEN)).resolves.toMatchObject({
      ok: false,
      error: { kind: 'api', status: 404, code: 'invitation_not_valid' },
    });
  });

  it('joinInvitation returns joined true for a new member', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { roomId: 3, roomName: 'Book club', joined: true })));
    await expect(joinInvitation(TOKEN)).resolves.toEqual({
      ok: true,
      data: { roomId: 3, roomName: 'Book club', joined: true },
    });
  });

  it('joinInvitation returns joined false for a user who is already a member', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { roomId: 3, roomName: 'Book club', joined: false })));
    await expect(joinInvitation(TOKEN)).resolves.toEqual({
      ok: true,
      data: { roomId: 3, roomName: 'Book club', joined: false },
    });
  });

  it.each(['room_full', 'room_limit_reached'])('joinInvitation maps %s to an api error', async (code) => {
    stubFetch(() => Promise.resolve(jsonResponse(409, { error: { code, message: 'Full.', requestId: 'r5' } })));
    await expect(joinInvitation(TOKEN)).resolves.toMatchObject({
      ok: false,
      error: { kind: 'api', status: 409, code },
    });
  });

  it.each([
    ['an empty room name', { roomId: 3, roomName: '', joined: true }],
    ['a room id that is not an integer', { roomId: '3', roomName: 'Book club', joined: true }],
  ])('joinInvitation rejects %s', async (_name, body) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, body)));
    await expect(joinInvitation(TOKEN)).resolves.toEqual({
      ok: false,
      error: { kind: 'invalid_response', status: 200 },
    });
  });
});
