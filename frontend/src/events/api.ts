import { requestJson, requestNoContent, type ApiResult, type Decoder } from '../api/client';
import { isBoolean, isRecord, isString } from '../api/guards';

/**
 * Typed calls for the events endpoints EV1 to EV10 and the points of a room, PT1 (docs/spec/events.md,
 * docs/spec/event-types.md, docs/spec/match-results.md and docs/spec/points-stats.md, section 7.2). Errors come back as the
 * shared `ApiResult`; the callers map `error.code` with `failureOf` (failures.ts). The time field is `startsAt` in every request and response (section
 * 7.2), in RFC 3339 UTC with 'Z' at minute precision (section 7.4).
 */

/** The API value of the one event type, football match (REQ-T002, REQ-T014). */
export const FOOTBALL_MATCH = 'football_match';
export type EventType = typeof FOOTBALL_MATCH;

/**
 * The type of an event and its team size, which come together (REQ-T014 to REQ-T017, REQ-T058): an
 * event with no type has no team size; a football match has one, the number of players of both
 * teams together. Every event answer (EV1 to EV4) carries both keys.
 */
export type EventKind = { type: null; teamSize: null } | { type: EventType; teamSize: number };

/** The fields of every event, whatever its type. */
export type EventBase = {
  id: number;
  name: string;
  startsAt: string;
  maximumUsers: number;
  participantCount: number;
};

/** An event as the room's event list shows it (EV2). */
export type EventSummary = EventBase & EventKind;

/** An event as the create and the change routes answer it (EV1, EV4). */
export type EventRecord = EventSummary & { roomId: number };

export type EventParticipant = {
  userId: number;
  login: string;
  name: string;
  surname: string;
  isCreator: boolean;
};

export type TeamName = 'A' | 'B';

/**
 * A person in a drawn team (REQ-T030, REQ-T032). `inEvent` is false when the person is no longer a
 * current participant. A person whose account is deleted is left out by the server.
 */
export type TeamMember = { userId: number; login: string; name: string; surname: string; inEvent: boolean };

/** One team of a draw, its members in the order the server sorted them (name, surname, user ID). */
export type DrawnTeam<T extends TeamName> = { team: T; members: TeamMember[] };

/**
 * A draw (EV9, and latestDraw of EV3): always two teams, A then B (REQ-T027). `drawnAt` is RFC 3339
 * in UTC to the second, for display only (REQ-T029).
 */
export type TeamDraw = { id: number; drawnAt: string; teams: [DrawnTeam<'A'>, DrawnTeam<'B'>] };

/**
 * The current result of a football match (EV3 `result`, the EV10 answer; REQ-M020, REQ-M070): the
 * winning team of the draw `drawId`, which is always the latest draw of the event. `declaredAt` is
 * RFC 3339 in UTC to the second. A match with no result, or a cleared one, has result null.
 */
export type MatchResult = { id: number; drawId: number; winningTeam: TeamName; declaredAt: string };

/**
 * The EV10 body (REQ-M071): the latest draw and its winning team; winningTeam null clears the result.
 * Both keys are always sent.
 */
export type ResultRequest = { drawId: number; winningTeam: TeamName | null };

/**
 * A row of the points list of a room (PT1, REQ-M052): an active member, their points (the wins,
 * points-stats REQ-PS020) and their appearances (REQ-PS010, REQ-PS050), counts of 0 or more. Every
 * match that gives a point also gives an appearance, so points are never above appearances (points-stats
 * section 4.3); the decoder refuses a row that breaks this.
 */
export type PointsRow = {
  userId: number;
  login: string;
  name: string;
  surname: string;
  points: number;
  appearances: number;
};

/**
 * The event page (EV3). `isCreator`, `isParticipant` and `viewerRemoved` describe the caller.
 * `viewerRemoved` is true when the caller was removed from the event, so a join is refused with 404
 * (REQ-E021); the page keeps Join enabled for that caller even when the event is full or past.
 * `latestDraw` is null for an event with no type and for a football match with no draw (REQ-T052).
 * `result` is null for an event with no type and for a football match with no current result; a
 * result always names `latestDraw` (REQ-M070).
 */
export type EventPage = EventRecord & {
  isCreator: boolean;
  isParticipant: boolean;
  viewerRemoved: boolean;
  participants: EventParticipant[];
  latestDraw: TeamDraw | null;
  result: MatchResult | null;
};

/** The fields that create (EV1) takes for every event; a change (EV4) takes any of them. */
type EventFields = { name: string; startsAt: string; maximumUsers: number };

/**
 * The create input (EV1): an event with no type, or a football match with its team size
 * (REQ-T010, REQ-T015). An event with no type is sent with neither a type nor a team size.
 */
export type EventDraft = (EventFields & { type: null }) | (EventFields & { type: EventType; teamSize: number });

/**
 * A change (EV4): any of the fields, and the team size of a football match (REQ-T019). There is no
 * type: it cannot be changed, and EV4 refuses a request that carries one (REQ-T011, REQ-T051).
 */
export type EventChanges = Partial<EventFields> & { teamSize?: number; type?: never };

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

/** RFC 3339 in UTC with 'Z', to the second: the time of a draw (event-types section 7.2). */
const UTC_SECOND = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/;

function isUtcSecond(value: unknown): value is string {
  return isString(value) && UTC_SECOND.test(value) && !Number.isNaN(Date.parse(value));
}

/** A team size as the API stores it: an even whole number of at least 2 (REQ-T016). */
function isTeamSize(value: unknown): value is number {
  return typeof value === 'number' && Number.isSafeInteger(value) && value >= 2 && value % 2 === 0;
}

function isTeamName(value: unknown): value is TeamName {
  return value === 'A' || value === 'B';
}

/** Maps every item with `decode`; the whole list fails when one item does. */
function decodeList<T>(value: unknown, decode: Decoder<T>): T[] | undefined {
  if (!Array.isArray(value)) return undefined;
  const items = value.map((item: unknown) => decode(item));
  return items.every((item): item is T => item !== undefined) ? items : undefined;
}

/** Both keys must be there: null and null for no type, or a football match with its team size. */
function decodeKind(value: Record<string, unknown>): EventKind | undefined {
  const { type, teamSize } = value;
  if (type === null && teamSize === null) return { type: null, teamSize: null };
  if (type === FOOTBALL_MATCH && isTeamSize(teamSize)) return { type: FOOTBALL_MATCH, teamSize };
  return undefined;
}

function decodeSummary(value: unknown): EventSummary | undefined {
  if (!isRecord(value)) return undefined;
  const { id, name, startsAt, maximumUsers, participantCount } = value;
  if (!isId(id) || !isNonEmptyString(name) || !isUtcMinute(startsAt)) return undefined;
  if (!isId(maximumUsers) || !isCount(participantCount)) return undefined;
  const kind = decodeKind(value);
  if (kind === undefined) return undefined;
  return { id, name, startsAt, maximumUsers, participantCount, ...kind };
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

function decodeMember(value: unknown): TeamMember | undefined {
  if (!isRecord(value)) return undefined;
  const { userId, login, name, surname, inEvent } = value;
  if (!isId(userId) || !isString(login) || !isString(name) || !isString(surname) || !isBoolean(inEvent)) {
    return undefined;
  }
  return { userId, login, name, surname, inEvent };
}

/** One team, which must be the expected one; its members keep the server's order. */
function decodeTeam<T extends TeamName>(value: unknown, team: T): DrawnTeam<T> | undefined {
  if (!isRecord(value) || value.team !== team) return undefined;
  const members = decodeList(value.members, decodeMember);
  return members === undefined ? undefined : { team, members };
}

/** Array.isArray narrows to any[]; the items of a response are unknown until decoded. */
function isList(value: unknown): value is unknown[] {
  return Array.isArray(value);
}

function decodeDraw(value: unknown): TeamDraw | undefined {
  if (!isRecord(value)) return undefined;
  const { id, drawnAt, teams } = value;
  if (!isId(id) || !isUtcSecond(drawnAt) || !isList(teams) || teams.length !== 2) return undefined;
  const [first, second] = teams;
  const teamA = decodeTeam(first, 'A');
  const teamB = decodeTeam(second, 'B');
  if (teamA === undefined || teamB === undefined) return undefined;
  return { id, drawnAt, teams: [teamA, teamB] };
}

/** The key must be there: null, or a draw. An event with no type has no draw (REQ-T052). */
function decodeLatestDraw(value: unknown): TeamDraw | null | undefined {
  return value === null ? null : decodeDraw(value);
}

/** A result names a winning team, 'A' or 'B'; a clear is result null, never a result with no team. */
function decodeResult(value: unknown): MatchResult | undefined {
  if (!isRecord(value)) return undefined;
  const { id, drawId, winningTeam, declaredAt } = value;
  if (!isId(id) || !isId(drawId) || !isTeamName(winningTeam) || !isUtcSecond(declaredAt)) return undefined;
  return { id, drawId, winningTeam, declaredAt };
}

/** The key must be there: null, or a result (REQ-M070). */
function decodeCurrentResult(value: unknown): MatchResult | null | undefined {
  return value === null ? null : decodeResult(value);
}

/**
 * The server guarantees that a result names the latest draw (so there is a draw, and the event is a
 * football match). A page that breaks this is refused, so the screen never shows a winner of other teams.
 */
function resultFitsDraw(result: MatchResult | null, latestDraw: TeamDraw | null): boolean {
  return result === null || (latestDraw !== null && result.drawId === latestDraw.id);
}

function decodePage(value: unknown): EventPage | undefined {
  if (!isRecord(value)) return undefined;
  const record = decodeRecord(value);
  const { isCreator, isParticipant, viewerRemoved } = value;
  const participants = decodeList(value.participants, decodeParticipant);
  const latestDraw = decodeLatestDraw(value.latestDraw);
  const result = decodeCurrentResult(value.result);
  if (
    record === undefined ||
    !isBoolean(isCreator) ||
    !isBoolean(isParticipant) ||
    !isBoolean(viewerRemoved) ||
    participants === undefined ||
    latestDraw === undefined ||
    result === undefined ||
    (record.type === null && latestDraw !== null) ||
    !resultFitsDraw(result, latestDraw)
  ) {
    return undefined;
  }
  return { ...record, isCreator, isParticipant, viewerRemoved, participants, latestDraw, result };
}

/** The EV10 answer: { result }, the stored result or null after a clear (REQ-M071). */
function decodeResultAnswer(value: unknown): MatchResult | null | undefined {
  return isRecord(value) ? decodeCurrentResult(value.result) : undefined;
}

/**
 * Both counts must be there (points-stats REQ-PS050). A row with more points than appearances is
 * refused, so the section shows its error instead of a win ratio above 100% (points-stats section 4.3,
 * AC-PS011).
 */
function decodePointsRow(value: unknown): PointsRow | undefined {
  if (!isRecord(value)) return undefined;
  const { userId, login, name, surname, points, appearances } = value;
  if (!isId(userId) || !isString(login) || !isString(name) || !isString(surname)) return undefined;
  if (!isCount(points) || !isCount(appearances) || points > appearances) return undefined;
  return { userId, login, name, surname, points, appearances };
}

/** The PT1 answer: { points: [...] }, kept in the server's order (REQ-M052). */
function decodePoints(value: unknown): PointsRow[] | undefined {
  return isRecord(value) ? decodeList(value.points, decodePointsRow) : undefined;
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

/**
 * The EV1 body. An event with no type sends the three fields only, as before event types; a
 * football match adds its type and team size (REQ-T015, REQ-T017). Other keys are never sent.
 */
function createBody(draft: EventDraft): Record<string, unknown> {
  const fields = { name: draft.name, startsAt: draft.startsAt, maximumUsers: draft.maximumUsers };
  return draft.type === null ? fields : { ...fields, type: draft.type, teamSize: draft.teamSize };
}

/**
 * The EV4 body: only the fields that EV4 takes, so a type is never sent (REQ-T051). A field that is
 * not given is undefined here, and JSON leaves it out: the server keeps its stored value.
 */
function changeBody(changes: EventChanges): Record<string, unknown> {
  const { name, startsAt, maximumUsers, teamSize } = changes;
  return { name, startsAt, maximumUsers, teamSize };
}

/** EV1: creates an event in the room; the caller becomes its creator and a participant. */
export function createEvent(roomId: number, draft: EventDraft): Promise<ApiResult<EventRecord>> {
  return requestJson('POST', eventsUrl(roomId), decodeRecord, createBody(draft));
}

/** EV3: the event page with its participants. */
export function getEvent(roomId: number, eventId: number): Promise<ApiResult<EventPage>> {
  return requestJson('GET', eventUrl(roomId, eventId), decodePage);
}

/** EV4: the creator changes the given fields only. */
export function updateEvent(roomId: number, eventId: number, changes: EventChanges): Promise<ApiResult<EventRecord>> {
  return requestJson('PATCH', eventUrl(roomId, eventId), decodeRecord, changeBody(changes));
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

/**
 * EV9: the creator draws two teams from the selected current participants (REQ-T020 to REQ-T022,
 * REQ-T053). The server answers 201 with the draw.
 */
export function drawTeams(roomId: number, eventId: number, userIds: readonly number[]): Promise<ApiResult<TeamDraw>> {
  return requestJson('POST', `${eventUrl(roomId, eventId)}/draws`, decodeDraw, { userIds: [...userIds] });
}

/**
 * EV10: the event creator declares, changes or clears the result of a football match (REQ-M071).
 * Only the two keys are sent, both always: winningTeam null clears, with the latest drawId. The
 * server answers 200 with the result, or null after a clear; a request that changes nothing answers
 * the unchanged result (REQ-M032).
 */
export function declareResult(
  roomId: number,
  eventId: number,
  request: ResultRequest,
): Promise<ApiResult<MatchResult | null>> {
  const body = { drawId: request.drawId, winningTeam: request.winningTeam };
  return requestJson('PUT', `${eventUrl(roomId, eventId)}/result`, decodeResultAnswer, body);
}

/** PT1: the points of every active member of the room, in the order the API sends them (REQ-M076). */
export function getPoints(roomId: number): Promise<ApiResult<PointsRow[]>> {
  return requestJson('GET', `${ROOMS}/${roomId}/points`, decodePoints);
}
