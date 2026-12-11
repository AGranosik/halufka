import { vi } from 'vitest';
import type {
  EventBase,
  EventKind,
  EventPage,
  EventParticipant,
  EventRecord,
  EventSummary,
  MatchResult,
  PointsRow,
  TeamDraw,
  TeamMember,
  TeamName,
} from './api';
import { ROOM_MEMBER, type Handler } from '../test/api';
import { jsonResponse } from '../test/fetch';

/**
 * Fixtures of the events tests. The network is faked at the boundary (test/api.ts); these are the
 * answers the API would give. Times are at 12:00 UTC, so the calendar day is the same in every
 * time zone the tests can run in.
 */

/** The test clock: the events screens compare times with this moment (fake Date only). */
export const NOW = new Date('2026-12-03T10:00:00Z');
export const PAST = '2026-11-28T12:00:00Z';
export const FUTURE = '2026-12-07T12:00:00Z';
export const LATER = '2026-12-12T12:00:00Z';

export const ROOM_ID = 3;
export const ROOM_NAME = 'Book club';
export const EVENT_ID = 21;
export const EVENT_NAME = 'Board game night';

export const EVENTS_URL = 'GET /api/v1/rooms/3/events';
export const EVENT_URL = 'GET /api/v1/rooms/3/events/21';
export const CREATE_URL = 'POST /api/v1/rooms/3/events';
export const UPDATE_URL = 'PATCH /api/v1/rooms/3/events/21';
export const DELETE_URL = 'DELETE /api/v1/rooms/3/events/21';
export const JOIN_URL = 'POST /api/v1/rooms/3/events/21/join';
export const LEAVE_URL = 'POST /api/v1/rooms/3/events/21/leave';
export const removeUrl = (userId: number): string => `DELETE /api/v1/rooms/3/events/21/participants/${userId}`;
export const DRAW_URL = 'POST /api/v1/rooms/3/events/21/draws';
export const RESULT_URL = 'PUT /api/v1/rooms/3/events/21/result';
export const POINTS_URL = 'GET /api/v1/rooms/3/points';

/** The signed-in user of the tests (test/api.ts USER): Anna Kovacs. */
export const VIEWER_ID = 7;

export const PETER: EventParticipant = { userId: 5, login: 'peter.h', name: 'Peter', surname: 'Hall', isCreator: true };
export const ANNA: EventParticipant = { userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', isCreator: false };
export const ANNA_CREATOR: EventParticipant = { ...ANNA, isCreator: true };
export const BEN: EventParticipant = { userId: 9, login: 'ben.carter', name: 'Ben', surname: 'Carter', isCreator: false };
export const MIRA: EventParticipant = { userId: 11, login: 'mira.patel', name: 'Mira', surname: 'Patel', isCreator: false };

/** The type and team size of an event with no type, as every event answer carries them (REQ-T014, REQ-T058). */
export const NO_TYPE = { type: null, teamSize: null } as const satisfies EventKind;

/** The type and team size of a football match with the given team size (players of both teams together). */
export const footballMatch = (teamSize: number): EventKind => ({ type: 'football_match', teamSize });

/** A person who joined after a draw, or who is in no team (event-types screens 03 and 04). */
export const KATRIN: EventParticipant = { userId: 13, login: 'katrin.m', name: 'Katrin', surname: 'Meyer', isCreator: false };

/** A person of a drawn team (REQ-T030): `inEvent` is false once they are no longer a participant. */
export function teamMember(participant: EventParticipant, inEvent = true): TeamMember {
  const { userId, login, name, surname } = participant;
  return { userId, login, name, surname, inEvent };
}

/** The time of a draw, to the second (event-types section 7.2); midday, so the day is the same in every zone. */
export const DRAWN_AT = '2026-12-05T12:42:05Z';

/** A draw (EV9 and latestDraw of EV3): Team A, then Team B, each in the order the server sorts them. */
export function drawOf(teamA: TeamMember[], teamB: TeamMember[], id = 12): TeamDraw {
  return {
    id,
    drawnAt: DRAWN_AT,
    teams: [
      { team: 'A', members: teamA },
      { team: 'B', members: teamB },
    ],
  };
}

/** The time of a declaration, to the second (match-results section 7.2); midday, so the day is the same in every zone. */
export const DECLARED_AT = '2026-12-05T12:47:31Z';

/**
 * A current result (EV3 `result`, the EV10 answer): the winning team of the draw with the given ID,
 * which is the latest draw of the page (REQ-M070). The draw ID is that of `drawOf` unless given.
 */
export function resultOf(winningTeam: TeamName, drawId = 12, id = 40): MatchResult {
  return { id, drawId, winningTeam, declaredAt: DECLARED_AT };
}

/**
 * A row of the room's points list (PT1) for a person (REQ-M052). Appearances default to the points
 * (every match won): never below them, as the decoder requires (points-stats section 4.3).
 */
export function pointsRow(
  person: Pick<EventParticipant, 'userId' | 'login' | 'name' | 'surname'>,
  points: number,
  appearances = points,
): PointsRow {
  const { userId, login, name, surname } = person;
  return { userId, login, name, surname, points, appearances };
}

/**
 * The PT1 answer of room 3 before any result: its members with 0 points. A room page reads it when it
 * opens (the Points section, match-results REQ-M064); the viewer is always listed (REQ-M051).
 */
export const NO_POINTS_BODY = { points: [pointsRow(ANNA, 0), pointsRow(PETER, 0)] };

/** Freezes the clock at NOW. Only Date is faked, so the user-event delays keep working. */
export function freezeClock(): void {
  vi.useFakeTimers({ toFake: ['Date'] });
  vi.setSystemTime(NOW);
}

/** A reply with a status and a JSON body, for stubApi. */
export const reply =
  (status: number, body: unknown): Handler =>
  () =>
    jsonResponse(status, body);

type PageOptions = {
  name?: string;
  startsAt?: string;
  maximumUsers?: number;
  isCreator?: boolean;
  isParticipant?: boolean;
  viewerRemoved?: boolean;
  participants?: EventParticipant[];
  participantCount?: number;
  /** No type unless given. */
  kind?: EventKind;
  latestDraw?: TeamDraw | null;
  /** The current result; it must name `latestDraw` (REQ-M070). None unless given. */
  result?: MatchResult | null;
};

/**
 * The event page (EV3) as the API answers it. The participant count defaults to the list length; the
 * event has no type, no draw and no result unless they are given.
 */
export function eventPage(options: PageOptions = {}): EventPage {
  const participants = options.participants ?? [PETER, MIRA, BEN];
  return {
    id: EVENT_ID,
    roomId: ROOM_ID,
    name: options.name ?? EVENT_NAME,
    startsAt: options.startsAt ?? FUTURE,
    maximumUsers: options.maximumUsers ?? 5,
    participantCount: options.participantCount ?? participants.length,
    ...(options.kind ?? NO_TYPE),
    isCreator: options.isCreator ?? false,
    isParticipant: options.isParticipant ?? false,
    viewerRemoved: options.viewerRemoved ?? false,
    participants,
    latestDraw: options.latestDraw ?? null,
    result: options.result ?? null,
  };
}

/** The participants of a page in which the viewer is the creator. */
export const CREATOR_PARTICIPANTS: EventParticipant[] = [ANNA_CREATOR, BEN, MIRA];

/** The events of room 3 in the order the API sends them (REQ-E040): time, then ID. */
export const LIST_SUMMARIES: EventSummary[] = [
  { id: 20, name: 'Hike to Lookout Hill', startsAt: PAST, maximumUsers: 6, participantCount: 2, ...NO_TYPE },
  { id: EVENT_ID, name: EVENT_NAME, startsAt: FUTURE, maximumUsers: 5, participantCount: 3, ...NO_TYPE },
  { id: 22, name: 'Quiz night', startsAt: LATER, maximumUsers: 4, participantCount: 4, ...NO_TYPE },
];

export const LIST_BODY = { events: LIST_SUMMARIES };
export const EMPTY_LIST_BODY = { events: [] };

/** The room page of the member of room 3 (the creator is Peter Hall). */
export const ROOM_AS_MEMBER = { ...ROOM_MEMBER, id: ROOM_ID, name: ROOM_NAME };

/** The record that create (EV1) and change (EV4) answer; an event with no type unless `kind` is given. */
export function eventRecord(overrides: Partial<EventBase> = {}, kind: EventKind = NO_TYPE): EventRecord {
  return {
    id: EVENT_ID,
    roomId: ROOM_ID,
    name: EVENT_NAME,
    startsAt: FUTURE,
    maximumUsers: 5,
    participantCount: 1,
    ...overrides,
    ...kind,
  };
}

/** The local value of a datetime-local input for an instant, as the browser shows it. */
export function localInputOf(iso: string): string {
  const date = new Date(iso);
  const pad = (value: number): string => String(value).padStart(2, '0');
  const day = `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
  return `${day}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

/** The UTC form of a local datetime-local value, as the API takes it (section 7.4). */
export function utcOfLocal(local: string): string {
  return `${new Date(local).toISOString().slice(0, 16)}:00Z`;
}
