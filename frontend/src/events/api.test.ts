import { describe, expect, it } from 'vitest';
import type { ApiResult } from '../api/client';
import { jsonResponse, stubFetch } from '../test/fetch';
import {
  createEvent,
  deleteEvent,
  getEvent,
  joinEvent,
  leaveEvent,
  listEvents,
  removeParticipant,
  updateEvent,
} from './api';

const ROOM_ID = 3;
const EVENT_ID = 21;
const USER_ID = 7;

const EVENT = { id: 21, name: 'Padel', startsAt: '2026-12-07T14:30:00Z', maximumUsers: 4, participantCount: 2 };
const RECORD = { ...EVENT, roomId: 3 };
const HOST = { userId: 1, login: 'peter.h', name: 'Peter', surname: 'Hall', isCreator: true };
const GUEST = { userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', isCreator: false };
const PAGE = { ...RECORD, isCreator: false, isParticipant: true, viewerRemoved: false, participants: [HOST, GUEST] };
const DRAFT = { name: 'Padel', startsAt: '2026-12-07T14:30:00Z', maximumUsers: 4 };
const JOIN = { eventId: 21, name: 'Padel', joined: true };

const ENVELOPE = { error: { code: 'not_found', message: 'Not found.', requestId: 'req-4' } };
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
    label: 'listEvents',
    run: () => listEvents(ROOM_ID),
    method: 'GET',
    url: '/api/v1/rooms/3/events',
    success: () => jsonResponse(200, { events: [EVENT] }),
    wrongBody: () => jsonResponse(200, {}),
  },
  {
    label: 'createEvent',
    run: () => createEvent(ROOM_ID, DRAFT),
    method: 'POST',
    url: '/api/v1/rooms/3/events',
    body: DRAFT,
    success: () => jsonResponse(201, RECORD),
    wrongBody: () => jsonResponse(201, { id: 21 }),
  },
  {
    label: 'getEvent',
    run: () => getEvent(ROOM_ID, EVENT_ID),
    method: 'GET',
    url: '/api/v1/rooms/3/events/21',
    success: () => jsonResponse(200, PAGE),
    wrongBody: () => jsonResponse(200, { id: 21 }),
  },
  {
    label: 'updateEvent',
    run: () => updateEvent(ROOM_ID, EVENT_ID, { maximumUsers: 5 }),
    method: 'PATCH',
    url: '/api/v1/rooms/3/events/21',
    body: { maximumUsers: 5 },
    success: () => jsonResponse(200, RECORD),
    wrongBody: () => jsonResponse(200, { id: 21 }),
  },
  {
    label: 'deleteEvent',
    run: () => deleteEvent(ROOM_ID, EVENT_ID),
    method: 'DELETE',
    url: '/api/v1/rooms/3/events/21',
    success: noContent,
  },
  {
    label: 'joinEvent',
    run: () => joinEvent(ROOM_ID, EVENT_ID),
    method: 'POST',
    url: '/api/v1/rooms/3/events/21/join',
    success: () => jsonResponse(200, JOIN),
    wrongBody: () => jsonResponse(200, { ...JOIN, joined: 'yes' }),
  },
  {
    label: 'leaveEvent',
    run: () => leaveEvent(ROOM_ID, EVENT_ID),
    method: 'POST',
    url: '/api/v1/rooms/3/events/21/leave',
    success: noContent,
  },
  {
    label: 'removeParticipant',
    run: () => removeParticipant(ROOM_ID, EVENT_ID, USER_ID),
    method: 'DELETE',
    url: '/api/v1/rooms/3/events/21/participants/7',
    success: noContent,
  },
];

const NO_CONTENT_ENDPOINTS = ENDPOINTS.filter((endpoint) => endpoint.wrongBody === undefined);
const DECODED_ENDPOINTS = ENDPOINTS.flatMap((endpoint) =>
  endpoint.wrongBody === undefined ? [] : [{ label: endpoint.label, run: endpoint.run, wrongBody: endpoint.wrongBody }],
);

describe('events API: request shape (EV1-EV8)', () => {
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

describe('events API: answers', () => {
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
      error: { kind: 'api', status: 404, code: 'not_found', message: 'Not found.', requestId: 'req-4' },
    });
  });

  it.each(ENDPOINTS)('$label reports a rejected fetch as a network error', async (endpoint) => {
    stubFetch(() => Promise.reject(new TypeError('Failed to fetch')));
    await expect(endpoint.run()).resolves.toEqual({ ok: false, error: { kind: 'network' } });
  });
});

describe('listEvents (EV2)', () => {
  it('returns the events in the order the API sends them', async () => {
    const later = { ...EVENT, id: 22, startsAt: '2026-12-08T09:00:00Z', participantCount: 0 };
    stubFetch(() => Promise.resolve(jsonResponse(200, { events: [EVENT, later] })));
    await expect(listEvents(ROOM_ID)).resolves.toEqual({ ok: true, data: [EVENT, later] });
  });

  it('accepts an empty list', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { events: [] })));
    await expect(listEvents(ROOM_ID)).resolves.toEqual({ ok: true, data: [] });
  });

  it.each([
    ['a maximum of 0', { ...EVENT, maximumUsers: 0 }],
    ['a negative participant count', { ...EVENT, participantCount: -1 }],
    ['a time with an offset instead of Z', { ...EVENT, startsAt: '2026-12-07T15:30:00+01:00' }],
    ['a time that is not a timestamp', { ...EVENT, startsAt: 'soon' }],
    ['an empty name', { ...EVENT, name: '' }],
    ['an event that is not an object', null],
  ])('rejects an event with %s', async (_name, event) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { events: [event] })));
    await expect(listEvents(ROOM_ID)).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });

  it('rejects a body without the events array', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { items: [] })));
    await expect(listEvents(ROOM_ID)).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });
});

describe('createEvent (EV1)', () => {
  it('returns the new event with its room', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(201, RECORD)));
    await expect(createEvent(ROOM_ID, DRAFT)).resolves.toEqual({ ok: true, data: RECORD });
  });

  it.each([
    ['validation_failed', 400],
    ['not_found', 404],
  ])('maps %s (HTTP %i) to an api error with its code', async (code, status) => {
    stubFetch(() => Promise.resolve(jsonResponse(status, { error: { code, message: 'Refused.', requestId: 'r1' } })));
    await expect(createEvent(ROOM_ID, DRAFT)).resolves.toMatchObject({
      ok: false,
      error: { kind: 'api', status, code },
    });
  });
});

describe('getEvent (EV3)', () => {
  it('returns the page with the caller flags and the participants in the order sent', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, PAGE)));
    await expect(getEvent(ROOM_ID, EVENT_ID)).resolves.toEqual({ ok: true, data: PAGE });
  });

  it('returns viewerRemoved true for a viewer who was removed from the event', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { ...PAGE, isParticipant: false, viewerRemoved: true })));
    await expect(getEvent(ROOM_ID, EVENT_ID)).resolves.toMatchObject({
      ok: true,
      data: { viewerRemoved: true, isParticipant: false },
    });
  });

  it.each([
    ['no viewerRemoved flag', { viewerRemoved: undefined }],
    ['a viewerRemoved that is not a boolean', { viewerRemoved: 'yes' }],
    ['a caller flag that is not a boolean', { isParticipant: 'yes' }],
    [
      'a participant with no login',
      { participants: [{ userId: 1, name: 'Peter', surname: 'Hall', isCreator: true }] },
    ],
    [
      'a participant with no creator flag',
      { participants: [{ userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs' }] },
    ],
    ['no participant list', { participants: undefined }],
  ])('rejects a page with %s', async (_name, change) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { ...PAGE, ...change })));
    await expect(getEvent(ROOM_ID, EVENT_ID)).resolves.toEqual({
      ok: false,
      error: { kind: 'invalid_response', status: 200 },
    });
  });
});

describe('updateEvent (EV4)', () => {
  it('sends only the field it is given', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(200, RECORD)));
    await updateEvent(ROOM_ID, EVENT_ID, { name: 'Padel night' });
    const [, init] = fetchMock.mock.calls[0] ?? [];
    const sent: unknown = typeof init?.body === 'string' ? JSON.parse(init.body) : undefined;
    expect(sent).toEqual({ name: 'Padel night' });
  });

  it.each([
    ['validation_failed', 400],
    ['not_creator', 403],
    ['max_below_participants', 409],
  ])('maps %s (HTTP %i) to an api error with its code', async (code, status) => {
    stubFetch(() => Promise.resolve(jsonResponse(status, { error: { code, message: 'Refused.', requestId: 'r2' } })));
    await expect(updateEvent(ROOM_ID, EVENT_ID, { maximumUsers: 1 })).resolves.toMatchObject({
      ok: false,
      error: { kind: 'api', status, code },
    });
  });
});

describe('joinEvent (EV6)', () => {
  it('returns joined true for a new participant', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, JOIN)));
    await expect(joinEvent(ROOM_ID, EVENT_ID)).resolves.toEqual({ ok: true, data: JOIN });
  });

  it('returns joined false for a current participant', async () => {
    const again = { ...JOIN, joined: false };
    stubFetch(() => Promise.resolve(jsonResponse(200, again)));
    await expect(joinEvent(ROOM_ID, EVENT_ID)).resolves.toEqual({ ok: true, data: again });
  });

  it.each([
    ['event_full', 409],
    ['event_passed', 409],
    ['not_found', 404],
  ])('maps %s (HTTP %i) to an api error with its code', async (code, status) => {
    stubFetch(() => Promise.resolve(jsonResponse(status, { error: { code, message: 'Refused.', requestId: 'r3' } })));
    await expect(joinEvent(ROOM_ID, EVENT_ID)).resolves.toMatchObject({
      ok: false,
      error: { kind: 'api', status, code },
    });
  });
});

describe('leave, remove and delete refusals', () => {
  it.each([
    { label: 'leaveEvent', run: () => leaveEvent(ROOM_ID, EVENT_ID), code: 'creator_cannot_leave', status: 409 },
    {
      label: 'removeParticipant',
      run: () => removeParticipant(ROOM_ID, EVENT_ID, USER_ID),
      code: 'cannot_remove_creator',
      status: 409,
    },
    { label: 'deleteEvent', run: () => deleteEvent(ROOM_ID, EVENT_ID), code: 'not_creator', status: 403 },
  ])('$label maps $code (HTTP $status) to an api error', async ({ run, code, status }) => {
    stubFetch(() => Promise.resolve(jsonResponse(status, { error: { code, message: 'Refused.', requestId: 'r4' } })));
    await expect(run()).resolves.toMatchObject({ ok: false, error: { kind: 'api', status, code } });
  });
});
