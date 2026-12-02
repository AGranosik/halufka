import { jsonResponse, stubFetch } from './fetch';

/** Fixtures and a route-keyed fetch stub. The network is the only thing faked. */

export const USER = { id: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', isAdmin: false };
export const ADMIN = { id: 1, login: 'peter.h', name: 'Peter', surname: 'Hall', isAdmin: true };

export const ME = 'GET /api/v1/auth/me';
export const LOGIN = 'POST /api/v1/auth/login';
export const REGISTER = 'POST /api/v1/auth/register';
export const LOGOUT = 'POST /api/v1/auth/logout';

export type Handler = () => Response | Promise<Response>;

export const userReply =
  (user: typeof USER, status = 200): Handler =>
  () =>
    jsonResponse(status, { user });

/** The error envelope as the backend writes it. The UI never shows the message. */
export const errorReply =
  (status: number, code: string, headers: Record<string, string> = {}): Handler =>
  () =>
    new Response(JSON.stringify({ error: { code, message: `server text for ${code}`, requestId: 'r1' } }), {
      status,
      headers,
    });

export const noSession: Handler = errorReply(401, 'unauthenticated');
export const serverError: Handler = errorReply(500, 'internal');
export const offline: Handler = () => Promise.reject(new TypeError('Failed to fetch'));

/** A reply that is held back until `release` is called, to observe the busy state. */
export function heldReply(reply: Handler): { handler: Handler; release: () => void } {
  let release: () => void = () => undefined;
  const gate = new Promise<void>((resolve) => {
    release = resolve;
  });
  return { handler: () => gate.then(reply), release: () => release() };
}

/**
 * Answers each "METHOD path" with its handlers in order; the last one repeats.
 * `bodies(route)` returns the parsed request bodies sent to a route.
 */
export function stubApi(routes: Record<string, Handler | Handler[]>) {
  const sent = new Map<string, unknown[]>();
  stubFetch((input, init) => {
    const route = `${init?.method ?? 'GET'} ${input}`;
    const handlers = [routes[route] ?? []].flat();
    const earlier = sent.get(route) ?? [];
    const handler = handlers[Math.min(earlier.length, handlers.length - 1)];
    if (!handler) return Promise.reject(new Error(`Unexpected request: ${route}`));
    const body: unknown = typeof init?.body === 'string' ? JSON.parse(init.body) : undefined;
    sent.set(route, [...earlier, body]);
    return Promise.resolve(handler());
  });
  return {
    bodies: (route: string): unknown[] => sent.get(route) ?? [],
    count: (route: string): number => sent.get(route)?.length ?? 0,
  };
}

export const RESET_CHECK = 'POST /api/v1/password-resets/check';
export const RESET_COMPLETE = 'POST /api/v1/password-resets/complete';
export const USERS = 'GET /api/v1/admin/users';
export const userRoute = (id: number): string => `GET /api/v1/admin/users/${id}`;
export const startResetRoute = (id: number): string => `POST /api/v1/admin/users/${id}/password-reset`;
export const cancelResetRoute = (id: number): string => `DELETE /api/v1/admin/users/${id}/password-reset`;
export const deleteRoute = (id: number): string => `DELETE /api/v1/admin/users/${id}`;

/** Rows of the admin list, in the shape of GET /api/v1/admin/users. */
export const ADMIN_ROW = { id: 1, login: 'peter.h', name: 'Peter', surname: 'Hall', status: 'active' };
export const ANNA_ROW = { id: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', status: 'active' };
export const LENA_ROW = { id: 9, login: 'lena.b', name: 'Lena', surname: 'Brandt', status: 'deleted' };

/** Users of GET /api/v1/admin/users/{id}. Midday, so the date is the same in every time zone. */
export const ADMIN_DETAIL = { ...ADMIN_ROW, registeredAt: '2026-01-03T12:00:00Z' };
export const ANNA_DETAIL = { ...ANNA_ROW, registeredAt: '2026-03-12T12:00:00Z' };
export const LENA_DETAIL = { ...LENA_ROW, registeredAt: '2026-02-21T12:00:00Z' };

/** Rooms: routes R1 to R3, R10 and R11 (docs/spec/rooms.md, section 7.1). */
export const ROOMS = 'GET /api/v1/rooms';
export const CREATE_ROOM = 'POST /api/v1/rooms';
export const CHECK = 'POST /api/v1/invitations/check';
export const JOIN = 'POST /api/v1/invitations/join';
export const roomRoute = (id: number): string => `GET /api/v1/rooms/${id}`;
export const renameRoute = (id: number): string => `PATCH /api/v1/rooms/${id}`;
export const deleteRoomRoute = (id: number): string => `DELETE /api/v1/rooms/${id}`;
export const leaveRoute = (id: number): string => `POST /api/v1/rooms/${id}/leave`;
export const removeMemberRoute = (roomId: number, userId: number): string =>
  `DELETE /api/v1/rooms/${roomId}/members/${userId}`;
export const createInvitationRoute = (id: number): string => `PUT /api/v1/rooms/${id}/invitation`;
export const revokeInvitationRoute = (id: number): string => `DELETE /api/v1/rooms/${id}/invitation`;

/** The answer of R8: the link (base address, "#", token) and its expiry time (REQ-R071). */
export const INVITATION_URL = 'https://localhost:3443#Qm4xP7sKd2VwLr9TnYb0aJfHe5UiGcZ1oXtN8vMlDqA';
export const NEW_INVITATION_URL = 'https://localhost:3443#Zr8kT2mWq5VnLx0PcAa3DbHe7UjGoY1sRtN9vKlEpBw';
export const INVITATION = { url: INVITATION_URL, expiresAt: '2026-12-09T12:00:00Z' };
export const NEW_INVITATION = { url: NEW_INVITATION_URL, expiresAt: '2026-12-09T12:00:00Z' };

/** Rows of GET /api/v1/rooms, as the API sends them (REQ-R061 order). */
export const BOOK_CLUB = { id: 3, name: 'Book club', role: 'creator', memberCount: 12 };
export const FLAT_CHORES = { id: 9, name: 'Flat 4B chores', role: 'creator', memberCount: 1 };
export const HIKING = { id: 12, name: 'Weekend hiking', role: 'member', memberCount: 4 };
export const BOOK_CLUB_TWIN = { id: 14, name: 'Book club', role: 'member', memberCount: 3 };

/** The room page of GET /api/v1/rooms/{id}: the creator sees the invitation status, a member does not. */
export const ROOM_CREATOR = {
  id: 3,
  name: 'Book club',
  role: 'creator',
  members: [
    { userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', role: 'creator' },
    { userId: 9, login: 'lena.b', name: 'Lena', surname: 'Brandt', role: 'member' },
  ],
  invitation: { active: true, expiresAt: '2026-12-07T12:00:00Z' },
};
export const ROOM_CREATOR_NO_LINK = { ...ROOM_CREATOR, invitation: { active: false, expiresAt: null } };
export const ROOM_ALONE = {
  id: 3,
  name: 'Trip',
  role: 'creator',
  members: [{ userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', role: 'creator' }],
  invitation: { active: false, expiresAt: null },
};
export const ROOM_MEMBER = {
  id: 12,
  name: 'Weekend hiking',
  role: 'member',
  members: [
    { userId: 5, login: 'peter.h', name: 'Peter', surname: 'Hall', role: 'creator' },
    { userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', role: 'member' },
  ],
};

export const roomsReply =
  (...rooms: object[]): Handler =>
  () =>
    jsonResponse(200, { rooms });
export const roomReply =
  (room: object, status = 200): Handler =>
  () =>
    jsonResponse(status, room);

/** R10 and R11 answers. */
export const checkReply = (roomId: number, roomName: string, isMember = false): Handler =>
  jsonReply(200, { roomId, roomName, isMember });
export const joinReply = (roomId: number, roomName: string, joined: boolean): Handler =>
  jsonReply(200, { roomId, roomName, joined });
const jsonReply =
  (status: number, body: object): Handler =>
  () =>
    jsonResponse(status, body);

export const noContent: Handler = () => new Response(null, { status: 204 });
export const usersReply =
  (...users: object[]): Handler =>
  () =>
    jsonResponse(200, { users });
export const detailReply =
  (user: object): Handler =>
  () =>
    jsonResponse(200, { user });
export const linkReply =
  (resetLink: string): Handler =>
  () =>
    jsonResponse(200, { resetLink });
