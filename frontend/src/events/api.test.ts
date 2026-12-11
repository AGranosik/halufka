import { describe, expect, it } from 'vitest';
import type { ApiResult } from '../api/client';
import { jsonResponse, stubFetch } from '../test/fetch';
import {
  createEvent,
  declareResult,
  deleteEvent,
  drawTeams,
  getEvent,
  getPoints,
  joinEvent,
  leaveEvent,
  listEvents,
  removeParticipant,
  updateEvent,
  type EventDraft,
} from './api';

const ROOM_ID = 3;
const EVENT_ID = 21;
const USER_ID = 7;

/** Both keys are always in an event answer: null and null for an event with no type (REQ-T014, REQ-T058). */
const NO_TYPE = { type: null, teamSize: null };
const EVENT = { id: 21, name: 'Padel', startsAt: '2026-12-07T14:30:00Z', maximumUsers: 4, participantCount: 2, ...NO_TYPE };
const MATCH = { ...EVENT, id: 22, name: 'Five a side', maximumUsers: 12, type: 'football_match', teamSize: 10 };
const RECORD = { ...EVENT, roomId: 3 };
const MATCH_RECORD = { ...MATCH, roomId: 3 };
const HOST = { userId: 1, login: 'peter.h', name: 'Peter', surname: 'Hall', isCreator: true };
const GUEST = { userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', isCreator: false };
const PAGE = {
  ...RECORD,
  isCreator: false,
  isParticipant: true,
  viewerRemoved: false,
  participants: [HOST, GUEST],
  latestDraw: null,
  result: null,
};
/** The fields of today's create body, in today's order. */
const DRAFT_FIELDS = { name: 'Padel', startsAt: '2026-12-07T14:30:00Z', maximumUsers: 4 };
const DRAFT: EventDraft = { ...DRAFT_FIELDS, type: null };
const MATCH_DRAFT: EventDraft = {
  name: 'Five a side',
  startsAt: '2026-12-07T14:30:00Z',
  maximumUsers: 12,
  type: 'football_match',
  teamSize: 10,
};
const JOIN = { eventId: 21, name: 'Padel', joined: true };

/** Team members as the server sorts them (name, surname, user ID); the client keeps that order. */
const ZOE = { userId: 30, login: 'zoe.w', name: 'Zoe', surname: 'Wright', inEvent: true };
const ADAM = { userId: 31, login: 'adam.b', name: 'Adam', surname: 'Brown', inEvent: false };
const HOST_MEMBER = { userId: 1, login: 'peter.h', name: 'Peter', surname: 'Hall', inEvent: true };
const GUEST_MEMBER = { userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', inEvent: true };
const DRAW = {
  id: 12,
  drawnAt: '2026-12-05T18:04:05Z',
  teams: [
    { team: 'A', members: [GUEST_MEMBER] },
    { team: 'B', members: [HOST_MEMBER] },
  ],
};
const MATCH_PAGE = { ...PAGE, ...MATCH_RECORD, teamSize: 2, latestDraw: DRAW };

/** The current result of MATCH_PAGE (REQ-M070): it names the latest draw; declaredAt is to the second. */
const RESULT = { id: 40, drawId: 12, winningTeam: 'A', declaredAt: '2026-12-07T16:02:09Z' };

/**
 * The points list of a room (PT1), in the order the server sorted it (REQ-M052), each row with its
 * appearances (points-stats REQ-PS050): fewer points than appearances, as many, 0 points with
 * appearances, and 0 of both.
 */
const ANNA_POINTS = { userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', points: 2, appearances: 5 };
const POINTS = [
  ANNA_POINTS,
  { userId: 30, login: 'zoe.w', name: 'Zoe', surname: 'Wright', points: 1, appearances: 1 },
  { userId: 11, login: 'mira.patel', name: 'Mira', surname: 'Patel', points: 0, appearances: 3 },
  { userId: 1, login: 'peter.h', name: 'Peter', surname: 'Hall', points: 0, appearances: 0 },
];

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
    body: DRAFT_FIELDS,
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
  {
    label: 'drawTeams',
    run: () => drawTeams(ROOM_ID, EVENT_ID, [7, 1]),
    method: 'POST',
    url: '/api/v1/rooms/3/events/21/draws',
    body: { userIds: [7, 1] },
    success: () => jsonResponse(201, DRAW),
    wrongBody: () => jsonResponse(201, { id: 12 }),
  },
  {
    label: 'declareResult',
    run: () => declareResult(ROOM_ID, EVENT_ID, { drawId: 12, winningTeam: 'A' }),
    method: 'PUT',
    url: '/api/v1/rooms/3/events/21/result',
    body: { drawId: 12, winningTeam: 'A' },
    success: () => jsonResponse(200, { result: RESULT }),
    wrongBody: () => jsonResponse(200, {}),
  },
  {
    label: 'getPoints',
    run: () => getPoints(ROOM_ID),
    method: 'GET',
    url: '/api/v1/rooms/3/points',
    success: () => jsonResponse(200, { points: POINTS }),
    wrongBody: () => jsonResponse(200, {}),
  },
];

const NO_CONTENT_ENDPOINTS = ENDPOINTS.filter((endpoint) => endpoint.wrongBody === undefined);
const DECODED_ENDPOINTS = ENDPOINTS.flatMap((endpoint) =>
  endpoint.wrongBody === undefined ? [] : [{ label: endpoint.label, run: endpoint.run, wrongBody: endpoint.wrongBody }],
);

describe('events API: request shape (EV1-EV10, PT1)', () => {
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

  it('returns the type and the team size of each event: a football match, and null and null for no type', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { events: [EVENT, MATCH] })));
    await expect(listEvents(ROOM_ID)).resolves.toEqual({ ok: true, data: [EVENT, MATCH] });
  });

  it('rejects a body without the events array', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { items: [] })));
    await expect(listEvents(ROOM_ID)).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });
});

const sentBody = (fetchMock: ReturnType<typeof stubFetch>): unknown => fetchMock.mock.calls[0]?.[1]?.body;

describe('createEvent (EV1)', () => {
  it('returns the new event with its room', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(201, RECORD)));
    await expect(createEvent(ROOM_ID, DRAFT)).resolves.toEqual({ ok: true, data: RECORD });
  });

  it('sends today\'s body, byte for byte, for an event with no type: no type and no team size', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(201, RECORD)));
    await createEvent(ROOM_ID, DRAFT);
    expect(sentBody(fetchMock)).toBe('{"name":"Padel","startsAt":"2026-12-07T14:30:00Z","maximumUsers":4}');
  });

  it('sends no team size for an event with no type, even when the input object carries one', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(201, RECORD)));
    const carried = { ...DRAFT_FIELDS, type: null, teamSize: 4 };
    await createEvent(ROOM_ID, carried);
    expect(sentBody(fetchMock)).toBe('{"name":"Padel","startsAt":"2026-12-07T14:30:00Z","maximumUsers":4}');
  });

  it('sends the type and the team size of a football match (REQ-T015, REQ-T058)', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(201, MATCH_RECORD)));
    await expect(createEvent(ROOM_ID, MATCH_DRAFT)).resolves.toEqual({ ok: true, data: MATCH_RECORD });
    expect(sentBody(fetchMock)).toBe(
      '{"name":"Five a side","startsAt":"2026-12-07T14:30:00Z","maximumUsers":12,"type":"football_match","teamSize":10}',
    );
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

describe('getEvent (EV3): the latest draw (REQ-T029, REQ-T030, REQ-T052)', () => {
  it('returns latestDraw null for an event with no type', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, PAGE)));
    await expect(getEvent(ROOM_ID, EVENT_ID)).resolves.toMatchObject({ ok: true, data: { type: null, latestDraw: null } });
  });

  it('returns latestDraw null for a football match with no draw', async () => {
    const page = { ...MATCH_PAGE, latestDraw: null };
    stubFetch(() => Promise.resolve(jsonResponse(200, page)));
    await expect(getEvent(ROOM_ID, EVENT_ID)).resolves.toEqual({ ok: true, data: page });
  });

  it('returns the draw with team A then team B, and the members in the order the server sent them', async () => {
    const draw = {
      ...DRAW,
      teams: [
        { team: 'A', members: [ZOE, GUEST_MEMBER] },
        { team: 'B', members: [ADAM, HOST_MEMBER] },
      ],
    };
    stubFetch(() => Promise.resolve(jsonResponse(200, { ...MATCH_PAGE, teamSize: 4, latestDraw: draw })));
    await expect(getEvent(ROOM_ID, EVENT_ID)).resolves.toMatchObject({ ok: true, data: { teamSize: 4, latestDraw: draw } });
  });

  it('accepts a team with no members, which happens when every member account was deleted', async () => {
    const draw = { ...DRAW, teams: [{ team: 'A', members: [] }, DRAW.teams[1]] };
    stubFetch(() => Promise.resolve(jsonResponse(200, { ...MATCH_PAGE, latestDraw: draw })));
    await expect(getEvent(ROOM_ID, EVENT_ID)).resolves.toMatchObject({ ok: true, data: { latestDraw: draw } });
  });

  it('accepts a draw time to the second, which is not a whole minute', async () => {
    const draw = { ...DRAW, drawnAt: '2026-12-05T18:04:59Z' };
    stubFetch(() => Promise.resolve(jsonResponse(200, { ...MATCH_PAGE, latestDraw: draw })));
    await expect(getEvent(ROOM_ID, EVENT_ID)).resolves.toMatchObject({ ok: true, data: { latestDraw: draw } });
  });

  const teamA = DRAW.teams[0];
  const teamB = DRAW.teams[1];
  it.each([
    ['no latestDraw key', { latestDraw: undefined }],
    ['a draw on an event with no type', { ...NO_TYPE, latestDraw: DRAW }],
    ['a draw that is not an object', { latestDraw: 'none' }],
    ['a draw with id 0', { latestDraw: { ...DRAW, id: 0 } }],
    ['a draw time with fractions of a second', { latestDraw: { ...DRAW, drawnAt: '2026-12-05T18:04:05.123Z' } }],
    ['a draw time with an offset instead of Z', { latestDraw: { ...DRAW, drawnAt: '2026-12-05T19:04:05+01:00' } }],
    ['a draw time that is not a timestamp', { latestDraw: { ...DRAW, drawnAt: 'soon' } }],
    ['a draw time that is not a real date', { latestDraw: { ...DRAW, drawnAt: '2026-13-05T18:04:05Z' } }],
    ['teams B then A', { latestDraw: { ...DRAW, teams: [teamB, teamA] } }],
    ['one team only', { latestDraw: { ...DRAW, teams: [teamA] } }],
    ['three teams', { latestDraw: { ...DRAW, teams: [teamA, teamB, teamB] } }],
    ['no team list', { latestDraw: { ...DRAW, teams: undefined } }],
    ['a team that is not an object', { latestDraw: { ...DRAW, teams: [teamA, 'B'] } }],
    ['a team with no member list', { latestDraw: { ...DRAW, teams: [teamA, { team: 'B' }] } }],
    ['a member that is not an object', { latestDraw: { ...DRAW, teams: [teamA, { team: 'B', members: [7] }] } }],
    [
      'a member with no inEvent flag',
      { latestDraw: { ...DRAW, teams: [teamA, { team: 'B', members: [{ ...HOST_MEMBER, inEvent: undefined }] }] } },
    ],
    [
      'a member whose inEvent is not a boolean',
      { latestDraw: { ...DRAW, teams: [teamA, { team: 'B', members: [{ ...HOST_MEMBER, inEvent: 'yes' }] }] } },
    ],
    [
      'a member with no login',
      { latestDraw: { ...DRAW, teams: [teamA, { team: 'B', members: [{ ...HOST_MEMBER, login: undefined }] }] } },
    ],
  ])('rejects a football match page with %s', async (_name, change) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { ...MATCH_PAGE, ...change })));
    await expect(getEvent(ROOM_ID, EVENT_ID)).resolves.toEqual({
      ok: false,
      error: { kind: 'invalid_response', status: 200 },
    });
  });
});

describe('event type and team size in every answer (REQ-T014, REQ-T050, REQ-T058)', () => {
  const ANSWERS = [
    { label: 'listEvents', run: () => listEvents(ROOM_ID), answer: (event: object) => ({ events: [event] }) },
    { label: 'createEvent', run: () => createEvent(ROOM_ID, DRAFT), answer: (event: object) => ({ ...event, roomId: 3 }) },
    {
      label: 'updateEvent',
      run: () => updateEvent(ROOM_ID, EVENT_ID, { name: 'Padel' }),
      answer: (event: object) => ({ ...event, roomId: 3 }),
    },
    { label: 'getEvent', run: () => getEvent(ROOM_ID, EVENT_ID), answer: (event: object) => ({ ...PAGE, ...event }) },
  ];

  it.each(ANSWERS)('$label accepts a football match with its team size', async ({ run, answer }) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, answer(MATCH))));
    await expect(run()).resolves.toMatchObject({ ok: true });
  });

  it.each(ANSWERS)('$label refuses an event without the type key', async ({ run, answer }) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, answer({ ...EVENT, type: undefined }))));
    await expect(run()).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });

  it.each([
    ['no teamSize key', { ...EVENT, teamSize: undefined }],
    ['an unknown type', { ...MATCH, type: 'basketball' }],
    ['a type that is a number', { ...MATCH, type: 5 }],
    ['a football match with team size null', { ...MATCH, teamSize: null }],
    ['an event with no type and a team size', { ...EVENT, teamSize: 4 }],
    ['an odd team size', { ...MATCH, teamSize: 3 }],
    ['a team size of 0', { ...MATCH, teamSize: 0 }],
    ['a negative team size', { ...MATCH, teamSize: -2 }],
    ['a team size that is not a whole number', { ...MATCH, teamSize: 2.5 }],
    ['a team size that is a string', { ...MATCH, teamSize: '4' }],
  ])('refuses an event with %s', async (_name, event) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { events: [event] })));
    await expect(listEvents(ROOM_ID)).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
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

  it('sends the team size of a football match (REQ-T019)', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(200, MATCH_RECORD)));
    await expect(updateEvent(ROOM_ID, EVENT_ID, { maximumUsers: 8, teamSize: 6 })).resolves.toEqual({
      ok: true,
      data: MATCH_RECORD,
    });
    expect(sentBody(fetchMock)).toBe('{"maximumUsers":8,"teamSize":6}');
  });

  it('never sends a type, because EV4 refuses any type key (REQ-T051)', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(200, RECORD)));
    // @ts-expect-error The change input has no type: the type of an event cannot be changed (REQ-T011, REQ-T051).
    await updateEvent(ROOM_ID, EVENT_ID, { name: 'Padel night', type: 'football_match' });
    expect(sentBody(fetchMock)).toBe('{"name":"Padel night"}');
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

describe('drawTeams (EV9)', () => {
  it('sends the user IDs in the order given and returns the draw (HTTP 201)', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(201, DRAW)));
    await expect(drawTeams(ROOM_ID, EVENT_ID, [7, 1])).resolves.toEqual({ ok: true, data: DRAW });
    expect(sentBody(fetchMock)).toBe('{"userIds":[7,1]}');
  });

  it('rejects a 201 body that is not a draw', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(201, { ...DRAW, teams: [DRAW.teams[0]] })));
    await expect(drawTeams(ROOM_ID, EVENT_ID, [7, 1])).resolves.toEqual({
      ok: false,
      error: { kind: 'invalid_response', status: 201 },
    });
  });

  it.each([
    ['not_football_match', 409],
    ['selected_not_participant', 409],
    ['validation_failed', 400],
    ['not_creator', 403],
    ['not_found', 404],
  ])('maps %s (HTTP %i) to an api error with its code', async (code, status) => {
    stubFetch(() => Promise.resolve(jsonResponse(status, { error: { code, message: 'Refused.', requestId: 'r5' } })));
    await expect(drawTeams(ROOM_ID, EVENT_ID, [7, 1])).resolves.toMatchObject({
      ok: false,
      error: { kind: 'api', status, code },
    });
  });
});

describe('getEvent (EV3): the current result (REQ-M070)', () => {
  it('returns result null for an event with no type', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, PAGE)));
    await expect(getEvent(ROOM_ID, EVENT_ID)).resolves.toMatchObject({ ok: true, data: { type: null, result: null } });
  });

  it('returns result null for a football match with no draw', async () => {
    const page = { ...MATCH_PAGE, latestDraw: null, result: null };
    stubFetch(() => Promise.resolve(jsonResponse(200, page)));
    await expect(getEvent(ROOM_ID, EVENT_ID)).resolves.toEqual({ ok: true, data: page });
  });

  it('returns result null for a football match with a draw and no result (or a cleared one)', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, MATCH_PAGE)));
    await expect(getEvent(ROOM_ID, EVENT_ID)).resolves.toMatchObject({ ok: true, data: { latestDraw: DRAW, result: null } });
  });

  it.each(['A', 'B'])('returns the result that names team %s of the latest draw, declaredAt to the second', async (team) => {
    const page = { ...MATCH_PAGE, result: { ...RESULT, winningTeam: team } };
    stubFetch(() => Promise.resolve(jsonResponse(200, page)));
    await expect(getEvent(ROOM_ID, EVENT_ID)).resolves.toEqual({ ok: true, data: page });
  });

  it('rejects a result on an event with no type, which has no draw', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { ...PAGE, result: RESULT })));
    await expect(getEvent(ROOM_ID, EVENT_ID)).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });

  it.each([
    ['no result key', { result: undefined }],
    ['a result that is not an object', { result: 'A' }],
    ['a result with no id', { result: { ...RESULT, id: undefined } }],
    ['a result with id 0', { result: { ...RESULT, id: 0 } }],
    ['a result whose drawId is a string', { result: { ...RESULT, drawId: '12' } }],
    ['a result whose drawId is not a whole number', { result: { ...RESULT, drawId: 12.5 } }],
    ['a result with team C', { result: { ...RESULT, winningTeam: 'C' } }],
    ['a result with a lower-case team', { result: { ...RESULT, winningTeam: 'a' } }],
    ['a result with winningTeam null, because a cleared result is result null', { result: { ...RESULT, winningTeam: null } }],
    ['a result with no declaredAt', { result: { ...RESULT, declaredAt: undefined } }],
    ['a declaredAt with fractions of a second', { result: { ...RESULT, declaredAt: '2026-12-07T16:02:09.123Z' } }],
    ['a declaredAt with an offset instead of Z', { result: { ...RESULT, declaredAt: '2026-12-07T17:02:09+01:00' } }],
    ['a declaredAt without seconds', { result: { ...RESULT, declaredAt: '2026-12-07T16:02Z' } }],
    ['a declaredAt that is not a real date', { result: { ...RESULT, declaredAt: '2026-13-07T16:02:09Z' } }],
    ['a result on a football match with no draw', { latestDraw: null, result: RESULT }],
    ['a result that names a draw other than the latest one', { result: { ...RESULT, drawId: 11 } }],
  ])('rejects a football match page with %s', async (_name, change) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { ...MATCH_PAGE, ...change })));
    await expect(getEvent(ROOM_ID, EVENT_ID)).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });
});

describe('declareResult (EV10)', () => {
  it('sends the draw and the winning team, byte for byte, and returns the stored result', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(200, { result: RESULT })));
    await expect(declareResult(ROOM_ID, EVENT_ID, { drawId: 12, winningTeam: 'A' })).resolves.toEqual({
      ok: true,
      data: RESULT,
    });
    expect(sentBody(fetchMock)).toBe('{"drawId":12,"winningTeam":"A"}');
  });

  it('sends winningTeam null with the drawId to clear the result, and returns result null', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(200, { result: null })));
    await expect(declareResult(ROOM_ID, EVENT_ID, { drawId: 12, winningTeam: null })).resolves.toEqual({
      ok: true,
      data: null,
    });
    expect(sentBody(fetchMock)).toBe('{"drawId":12,"winningTeam":null}');
  });

  it('sends only drawId and winningTeam, even when the input object carries more', async () => {
    const fetchMock = stubFetch(() => Promise.resolve(jsonResponse(200, { result: RESULT })));
    const carried = { id: 40, declaredAt: RESULT.declaredAt, drawId: 12, winningTeam: 'B' as const };
    await declareResult(ROOM_ID, EVENT_ID, carried);
    expect(sentBody(fetchMock)).toBe('{"drawId":12,"winningTeam":"B"}');
  });

  it.each([
    ['no result key', {}],
    ['a result that is not an object', { result: 'A' }],
    ['a result with team C', { result: { ...RESULT, winningTeam: 'C' } }],
    ['a result with no declaredAt', { result: { ...RESULT, declaredAt: undefined } }],
  ])('rejects a 200 body with %s', async (_name, body) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, body)));
    await expect(declareResult(ROOM_ID, EVENT_ID, { drawId: 12, winningTeam: 'A' })).resolves.toEqual({
      ok: false,
      error: { kind: 'invalid_response', status: 200 },
    });
  });

  it.each([
    ['origin_forbidden', 403],
    ['not_creator', 403],
    ['not_found', 404],
    ['not_football_match', 409],
    ['validation_failed', 400],
    ['event_not_finished', 409],
    ['no_draw', 409],
    ['draw_not_latest', 409],
  ])('maps %s (HTTP %i) to an api error with its code', async (code, status) => {
    stubFetch(() => Promise.resolve(jsonResponse(status, { error: { code, message: 'Refused.', requestId: 'r6' } })));
    await expect(declareResult(ROOM_ID, EVENT_ID, { drawId: 12, winningTeam: 'A' })).resolves.toMatchObject({
      ok: false,
      error: { kind: 'api', status, code },
    });
  });
});

describe('getPoints (PT1)', () => {
  it('returns the rows in the order the server sent them, members with 0 points included (REQ-M051, REQ-M052)', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { points: POINTS })));
    await expect(getPoints(ROOM_ID)).resolves.toEqual({ ok: true, data: POINTS });
  });

  it('keeps the appearances of every row, 0 included, next to its points (points-stats REQ-PS050)', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { points: POINTS })));
    const answer = await getPoints(ROOM_ID);
    expect(answer.ok && answer.data.map((row) => [row.points, row.appearances])).toEqual([
      [2, 5],
      [1, 1],
      [0, 3],
      [0, 0],
    ]);
  });

  it('accepts an empty list: the shape is valid, although the server always lists its caller', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { points: [] })));
    await expect(getPoints(ROOM_ID)).resolves.toEqual({ ok: true, data: [] });
  });

  const row = ANNA_POINTS;
  it.each([
    ['negative points', { ...row, points: -1 }],
    ['points that are not a whole number', { ...row, points: 1.5 }],
    ['points that are a string', { ...row, points: '2' }],
    ['no points', { ...row, points: undefined }],
    ['negative appearances', { ...row, appearances: -1 }],
    ['appearances that are not a whole number', { ...row, appearances: 5.5 }],
    ['appearances that are a string', { ...row, appearances: '5' }],
    ['appearances null', { ...row, appearances: null }],
    ['no appearances', { ...row, appearances: undefined }],
    ['more points than appearances, which no match can give (points-stats section 4.3)', { ...row, points: 6, appearances: 5 }],
    ['a point and 0 appearances', { ...row, points: 1, appearances: 0 }],
    ['a user ID of 0', { ...row, userId: 0 }],
    ['no login', { ...row, login: undefined }],
    ['a name that is not a string', { ...row, name: 7 }],
    ['no surname', { ...row, surname: undefined }],
    ['a row that is not an object', null],
  ])('rejects a row with %s', async (_name, bad) => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { points: [bad] })));
    await expect(getPoints(ROOM_ID)).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });

  it('rejects a body without the points array', async () => {
    stubFetch(() => Promise.resolve(jsonResponse(200, { rows: POINTS })));
    await expect(getPoints(ROOM_ID)).resolves.toEqual({ ok: false, error: { kind: 'invalid_response', status: 200 } });
  });
});
