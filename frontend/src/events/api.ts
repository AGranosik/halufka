import { requestJson, requestNoContent, type ApiResult, type Decoder } from '../api/client';
import { isBoolean, isRecord, isString } from '../api/guards';

/**
 * Typed calls for the events endpoints EV1 to EV8 (docs/spec/events.md, section 7.2). Errors come
 * back as the shared `ApiResult`; the callers map `error.code` with `failureOf` (failures.ts).
 * The time field is `startsAt` in every request and response (section 7.2), in RFC 3339 UTC with
 * 'Z' at minute precision (section 7.4).
 */

/** An event as the room's event list shows it (EV2). */
export type EventSummary = {
  id: number;
  name: string;
  startsAt: string;
  maximumUsers: number;
  participantCount: number;
};

/** An event as the create and the change routes answer it (EV1, EV4). */
export type EventRecord = EventSummary & { roomId: number };

export type EventParticipant = {
  userId: number;
  login: string;
  name: string;
  surname: string;
  isCreator: boolean;
};

/**
 * The event page (EV3). `isCreator`, `isParticipant` and `viewerRemoved` describe the caller.
 * `viewerRemoved` is true when the caller was removed from the event, so a join is refused with 404
 * (REQ-E021); the page keeps Join enabled for that caller even when the event is full or past.
 */
export type EventPage = EventRecord & {
  isCreator: boolean;
  isParticipant: boolean;
  viewerRemoved: boolean;
  participants: EventParticipant[];
};

/** The fields that create (EV1) takes; a change (EV4) takes any of them. */
export type EventDraft = { name: string; startsAt: string; maximumUsers: number };

export type EventChanges = Partial<EventDraft>;

/** The answer of EV6. `joined` is false when the caller was already a current participant (REQ-E063). */
export type EventJoin = { eventId: number; name: string; joined: boolean };

/** A database id as sent in JSON: a positive integer that survives the round trip. */
function isId(value: unknown): value is number {
  return typeof value === 'number' && Number.isSafeInteger(value) && value > 0;
}

/** A count such as the participant count: zero or a positive integer. */
function isCount(value: unknown): value is number {
  return typeof value === 'number' && Number.isSafeInteger(value) && value >= 0;
}

function isNonEmptyString(value: unknown): value is string {
  return isString(value) && value.length > 0;
}

/** RFC 3339 in UTC with 'Z', at minute precision (section 7.4). */
const UTC_MINUTE = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:00Z$/;

function isUtcMinute(value: unknown): value is string {
  return isString(value) && UTC_MINUTE.test(value);
}

/** Maps every item with `decode`; the whole list fails when one item does. */
function decodeList<T>(value: unknown, decode: Decoder<T>): T[] | undefined {
  if (!Array.isArray(value)) return undefined;
  const items = value.map((item: unknown) => decode(item));
  return items.every((item): item is T => item !== undefined) ? items : undefined;
}

function decodeSummary(value: unknown): EventSummary | undefined {
  if (!isRecord(value)) return undefined;
  const { id, name, startsAt, maximumUsers, participantCount } = value;
  if (!isId(id) || !isNonEmptyString(name) || !isUtcMinute(startsAt)) return undefined;
  if (!isId(maximumUsers) || !isCount(participantCount)) return undefined;
  return { id, name, startsAt, maximumUsers, participantCount };
}

function decodeRecord(value: unknown): EventRecord | undefined {
  if (!isRecord(value)) return undefined;
  const summary = decodeSummary(value);
  const { roomId } = value;
  return summary !== undefined && isId(roomId) ? { ...summary, roomId } : undefined;
}

function decodeEventList(value: unknown): EventSummary[] | undefined {
  return isRecord(value) ? decodeList(value.events, decodeSummary) : undefined;
}

function decodeParticipant(value: unknown): EventParticipant | undefined {
  if (!isRecord(value)) return undefined;
  const { userId, login, name, surname, isCreator } = value;
  if (!isId(userId) || !isString(login) || !isString(name) || !isString(surname) || !isBoolean(isCreator)) {
    return undefined;
  }
  return { userId, login, name, surname, isCreator };
}

function decodePage(value: unknown): EventPage | undefined {
  if (!isRecord(value)) return undefined;
  const record = decodeRecord(value);
  const { isCreator, isParticipant, viewerRemoved } = value;
  const participants = decodeList(value.participants, decodeParticipant);
  if (
    record === undefined ||
    !isBoolean(isCreator) ||
    !isBoolean(isParticipant) ||
    !isBoolean(viewerRemoved) ||
    participants === undefined
  ) {
    return undefined;
  }
  return { ...record, isCreator, isParticipant, viewerRemoved, participants };
}

function decodeJoin(value: unknown): EventJoin | undefined {
  if (!isRecord(value)) return undefined;
  const { eventId, name, joined } = value;
  if (!isId(eventId) || !isNonEmptyString(name) || !isBoolean(joined)) return undefined;
  return { eventId, name, joined };
}

const ROOMS = '/api/v1/rooms';

function eventsUrl(roomId: number): string {
  return `${ROOMS}/${roomId}/events`;
}

function eventUrl(roomId: number, eventId: number): string {
  return `${eventsUrl(roomId)}/${eventId}`;
}

/** EV2: the events of a room, in the order the API sends them. */
export function listEvents(roomId: number): Promise<ApiResult<EventSummary[]>> {
  return requestJson('GET', eventsUrl(roomId), decodeEventList);
}

/** EV1: creates an event in the room; the caller becomes its creator and a participant. */
export function createEvent(roomId: number, draft: EventDraft): Promise<ApiResult<EventRecord>> {
  const body = { name: draft.name, startsAt: draft.startsAt, maximumUsers: draft.maximumUsers };
  return requestJson('POST', eventsUrl(roomId), decodeRecord, body);
}

/** EV3: the event page with its participants. */
export function getEvent(roomId: number, eventId: number): Promise<ApiResult<EventPage>> {
  return requestJson('GET', eventUrl(roomId, eventId), decodePage);
}

/** EV4: the creator changes the given fields only. */
export function updateEvent(roomId: number, eventId: number, changes: EventChanges): Promise<ApiResult<EventRecord>> {
  return requestJson('PATCH', eventUrl(roomId, eventId), decodeRecord, changes);
}

/** EV5: the creator deletes the event (a soft delete). */
export function deleteEvent(roomId: number, eventId: number): Promise<ApiResult<void>> {
  return requestNoContent('DELETE', eventUrl(roomId, eventId));
}

/** EV6: the caller joins the event. */
export function joinEvent(roomId: number, eventId: number): Promise<ApiResult<EventJoin>> {
  return requestJson('POST', `${eventUrl(roomId, eventId)}/join`, decodeJoin);
}

/** EV7: a participant who is not the creator leaves the event. */
export function leaveEvent(roomId: number, eventId: number): Promise<ApiResult<void>> {
  return requestNoContent('POST', `${eventUrl(roomId, eventId)}/leave`);
}

/** EV8: the creator removes a participant. `userId` is a path value. */
export function removeParticipant(roomId: number, eventId: number, userId: number): Promise<ApiResult<void>> {
  return requestNoContent('DELETE', `${eventUrl(roomId, eventId)}/participants/${userId}`);
}
