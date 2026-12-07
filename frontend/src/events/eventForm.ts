import { formatExpiry } from '../rooms/format';
import { checkRoomName, type RoomNameError } from '../rooms/roomName';
import type { EventChanges, EventDraft, EventType } from './api';

/**
 * The event form rules, checked before submit for feedback. The server checks them again and is
 * the authority (REQ-E075). Every function takes "now" as an argument, so the rules are testable.
 */

/** The maximum number of users of an event: a whole number from 2 to 50 (REQ-E013). */
export const MIN_MAXIMUM_USERS = 2;
export const MAX_MAXIMUM_USERS = 50;

export type EventNameCheck = { ok: true; name: string } | { ok: false; error: RoomNameError; count: number };

/** The event name follows the room name rules by reference (REQ-E008). */
export function checkEventName(raw: string): EventNameCheck {
  return checkRoomName(raw);
}

export type MaximumCheck = { ok: true; value: number } | { ok: false; error: 'invalid' };

export function checkMaximumUsers(raw: string): MaximumCheck {
  const text = raw.trim();
  if (!/^\d+$/.test(text)) return { ok: false, error: 'invalid' };
  const value = Number(text);
  if (value < MIN_MAXIMUM_USERS || value > MAX_MAXIMUM_USERS) return { ok: false, error: 'invalid' };
  return { ok: true, value };
}

/**
 * The team size of a football match: the players of both teams together, an even whole number from
 * 2 to 50 (REQ-T016), and not above the maximum users (REQ-T018).
 */
export const MIN_TEAM_SIZE = 2;
export const MAX_TEAM_SIZE = 50;

/**
 * `missing`: nothing entered (REQ-T015). `invalid`: not an even whole number from 2 to 50
 * (REQ-T016). `above_maximum`: more than the maximum users (REQ-T018); which field shows it is the
 * screen's choice.
 */
export type TeamSizeError = 'missing' | 'invalid' | 'above_maximum';

export type TeamSizeCheck = { ok: true; value: number } | { ok: false; error: TeamSizeError };

/**
 * Checks a team size as typed. `maximumUsers` is the checked maximum of the same form, or null when
 * the maximum is not valid: then only the team size's own rules are checked.
 */
export function checkTeamSize(raw: string, maximumUsers: number | null): TeamSizeCheck {
  const text = raw.trim();
  if (text === '') return { ok: false, error: 'missing' };
  if (!/^\d+$/.test(text)) return { ok: false, error: 'invalid' };
  const value = Number(text);
  if (value < MIN_TEAM_SIZE || value > MAX_TEAM_SIZE || value % 2 !== 0) return { ok: false, error: 'invalid' };
  if (maximumUsers !== null && value > maximumUsers) return { ok: false, error: 'above_maximum' };
  return { ok: true, value };
}

export type StartsAtError = 'missing' | 'invalid' | 'past';

export type StartsAtCheck = { ok: true; startsAt: string } | { ok: false; error: StartsAtError };

/** The value of a datetime-local input: YYYY-MM-DDTHH:mm, in the local time zone. */
const LOCAL_INPUT = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/;

const pad = (value: number): string => String(value).padStart(2, '0');

function localInputOf(date: Date): string {
  const day = `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
  return `${day}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

/** The local time of a datetime-local value, or undefined when it is not a real date and time. */
function parseLocalInput(value: string): Date | undefined {
  if (!LOCAL_INPUT.test(value)) return undefined;
  const date = new Date(value);
  // A date such as 31 February is rolled over by Date, so the round trip must give the same text.
  if (Number.isNaN(date.getTime()) || localInputOf(date) !== value) return undefined;
  return date;
}

/** RFC 3339 in UTC with 'Z' at minute precision, for example 2026-12-07T13:30:00Z (section 7.4). */
function toUtcMinute(date: Date): string {
  return `${date.toISOString().slice(0, 16)}:00Z`;
}

/** The start of the current minute: a time equal to now, to the minute, counts as past (REQ-E014). */
function floorToMinute(now: Date): number {
  return Math.floor(now.getTime() / 60_000) * 60_000;
}

/** The form value of a stored time (UTC), in the local time zone, for the edit dialog. */
export function toLocalInputValue(startsAt: string): string {
  return localInputOf(new Date(startsAt));
}

/**
 * Checks a start time typed in local time. When `storedStartsAt` is given (an edit) and the time is
 * unchanged, the past-time rule is not applied (REQ-E034).
 */
export function checkStartsAt(local: string, now: Date, storedStartsAt?: string): StartsAtCheck {
  const text = local.trim();
  if (text === '') return { ok: false, error: 'missing' };
  const date = parseLocalInput(text);
  if (date === undefined) return { ok: false, error: 'invalid' };
  const startsAt = toUtcMinute(date);
  if (startsAt === storedStartsAt) return { ok: true, startsAt };
  if (date.getTime() <= floorToMinute(now)) return { ok: false, error: 'past' };
  return { ok: true, startsAt };
}

/** The time of an event in the viewer's time zone, with the zone shown (REQ-E011, REQ-E012). */
export function formatEventTime(startsAt: string): string {
  return formatExpiry(startsAt);
}

export type EventFormValues = { name: string; startsAt: string; maximumUsers: string };

/**
 * The type part of the form (REQ-T040, REQ-T046): no type, or a football match with its team size
 * as typed. On the create page it is the chosen type; in the edit dialog, the stored one.
 */
export type EventKindValues = { type: null } | { type: EventType; teamSize: string };

/** The first error of each field; a field with no error has no key. */
export type EventFieldErrors = {
  name?: { error: RoomNameError; count: number };
  startsAt?: StartsAtError;
  maximumUsers?: 'invalid';
  teamSize?: TeamSizeError;
};

export type EventFormCheck = { ok: true; draft: EventDraft } | { ok: false; errors: EventFieldErrors };

/** A field of the form, in the order of the form (the focus goes to the first one with an error). */
export type EventField = keyof EventFieldErrors;

const FIELD_ORDER: readonly EventField[] = ['name', 'startsAt', 'maximumUsers', 'teamSize'];

/** The first field, in the order of the form, that has an error; undefined when none has. */
export function firstErrorField(errors: EventFieldErrors): EventField | undefined {
  return FIELD_ORDER.find((field) => errors[field] !== undefined);
}

/**
 * The errors after a change of `field`: its own error is dropped. A team size above the maximum can
 * be fixed in either field, so a change of the maximum drops it too (U5); the other team size errors
 * stay until the team size changes. The given errors are not changed.
 */
export function clearFieldError(errors: EventFieldErrors, field: EventField): EventFieldErrors {
  const next = { ...errors };
  delete next[field];
  if (field === 'maximumUsers' && next.teamSize === 'above_maximum') delete next.teamSize;
  return next;
}

export type EventFormContext = { now: Date; storedStartsAt?: string };

type KindCheck =
  | { ok: true; kind: { type: null } | { type: EventType; teamSize: number } }
  | { ok: false; error: TeamSizeError };

/** No team size is checked while no type is chosen; a football match checks it against the maximum. */
function checkKind(kind: EventKindValues, maximum: MaximumCheck): KindCheck {
  if (kind.type === null) return { ok: true, kind: { type: null } };
  const teamSize = checkTeamSize(kind.teamSize, maximum.ok ? maximum.value : null);
  return teamSize.ok ? { ok: true, kind: { type: kind.type, teamSize: teamSize.value } } : teamSize;
}

/**
 * Checks the whole form and reports every wrong field, so the screen can show them all at once.
 * `kind` is the type part; with none given the event has no type, as before event types.
 */
export function checkEventForm(
  values: EventFormValues,
  context: EventFormContext,
  kind: EventKindValues = { type: null },
): EventFormCheck {
  const name = checkEventName(values.name);
  const maximum = checkMaximumUsers(values.maximumUsers);
  const startsAt = checkStartsAt(values.startsAt, context.now, context.storedStartsAt);
  const typed = checkKind(kind, maximum);
  if (name.ok && maximum.ok && startsAt.ok && typed.ok) {
    const fields = { name: name.name, startsAt: startsAt.startsAt, maximumUsers: maximum.value };
    return { ok: true, draft: { ...fields, ...typed.kind } };
  }
  const errors: EventFieldErrors = {};
  if (!name.ok) errors.name = { error: name.error, count: name.count };
  if (!startsAt.ok) errors.startsAt = startsAt.error;
  if (!maximum.ok) errors.maximumUsers = maximum.error;
  if (!typed.ok) errors.teamSize = typed.error;
  return { ok: false, errors };
}

/**
 * The change (EV4) of a checked edit form: every field, and the team size of a football match.
 * Never the type, which cannot be changed (REQ-T011, REQ-T051); no team size for an event with no
 * type (REQ-T017).
 */
export function toEventChanges(draft: EventDraft): EventChanges {
  const fields = { name: draft.name, startsAt: draft.startsAt, maximumUsers: draft.maximumUsers };
  return draft.type === null ? fields : { ...fields, teamSize: draft.teamSize };
}
