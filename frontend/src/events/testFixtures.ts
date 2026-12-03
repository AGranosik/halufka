import { vi } from 'vitest';
import type { EventPage, EventParticipant, EventRecord, EventSummary } from './api';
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

/** The signed-in user of the tests (test/api.ts USER): Anna Kovacs. */
export const VIEWER_ID = 7;

export const PETER: EventParticipant = { userId: 5, login: 'peter.h', name: 'Peter', surname: 'Hall', isCreator: true };
export const ANNA: EventParticipant = { userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', isCreator: false };
export const ANNA_CREATOR: EventParticipant = { ...ANNA, isCreator: true };
export const BEN: EventParticipant = { userId: 9, login: 'ben.carter', name: 'Ben', surname: 'Carter', isCreator: false };
export const MIRA: EventParticipant = { userId: 11, login: 'mira.patel', name: 'Mira', surname: 'Patel', isCreator: false };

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
};

/** The event page (EV3) as the API answers it. The participant count defaults to the list length. */
export function eventPage(options: PageOptions = {}): EventPage {
  const participants = options.participants ?? [PETER, MIRA, BEN];
  return {
    id: EVENT_ID,
    roomId: ROOM_ID,
    name: options.name ?? EVENT_NAME,
    startsAt: options.startsAt ?? FUTURE,
    maximumUsers: options.maximumUsers ?? 5,
    participantCount: options.participantCount ?? participants.length,
    isCreator: options.isCreator ?? false,
    isParticipant: options.isParticipant ?? false,
    viewerRemoved: options.viewerRemoved ?? false,
    participants,
  };
}

/** The participants of a page in which the viewer is the creator. */
export const CREATOR_PARTICIPANTS: EventParticipant[] = [ANNA_CREATOR, BEN, MIRA];

/** The events of room 3 in the order the API sends them (REQ-E040): time, then ID. */
export const LIST_SUMMARIES: EventSummary[] = [
  { id: 20, name: 'Hike to Lookout Hill', startsAt: PAST, maximumUsers: 6, participantCount: 2 },
  { id: EVENT_ID, name: EVENT_NAME, startsAt: FUTURE, maximumUsers: 5, participantCount: 3 },
  { id: 22, name: 'Quiz night', startsAt: LATER, maximumUsers: 4, participantCount: 4 },
];

export const LIST_BODY = { events: LIST_SUMMARIES };
export const EMPTY_LIST_BODY = { events: [] };

/** The room page of the member of room 3 (the creator is Peter Hall). */
export const ROOM_AS_MEMBER = { ...ROOM_MEMBER, id: ROOM_ID, name: ROOM_NAME };

/** The record that create (EV1) and change (EV4) answer. */
export function eventRecord(overrides: Partial<EventSummary> = {}): EventRecord {
  return {
    id: EVENT_ID,
    roomId: ROOM_ID,
    name: EVENT_NAME,
    startsAt: FUTURE,
    maximumUsers: 5,
    participantCount: 1,
    ...overrides,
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
