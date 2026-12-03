import { formatExpiry } from '../rooms/format';
import { checkRoomName, type RoomNameError } from '../rooms/roomName';
import type { EventDraft } from './api';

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

/** The first error of each field; a field with no error has no key. */
export type EventFieldErrors = {
  name?: { error: RoomNameError; count: number };
  startsAt?: StartsAtError;
  maximumUsers?: 'invalid';
};

export type EventFormCheck = { ok: true; draft: EventDraft } | { ok: false; errors: EventFieldErrors };

export type EventFormContext = { now: Date; storedStartsAt?: string };

/** Checks the whole form and reports every wrong field, so the screen can show them all at once. */
export function checkEventForm(values: EventFormValues, context: EventFormContext): EventFormCheck {
  const name = checkEventName(values.name);
  const maximum = checkMaximumUsers(values.maximumUsers);
  const startsAt = checkStartsAt(values.startsAt, context.now, context.storedStartsAt);
  if (name.ok && maximum.ok && startsAt.ok) {
    return { ok: true, draft: { name: name.name, startsAt: startsAt.startsAt, maximumUsers: maximum.value } };
  }
  const errors: EventFieldErrors = {};
  if (!name.ok) errors.name = { error: name.error, count: name.count };
  if (!startsAt.ok) errors.startsAt = startsAt.error;
  if (!maximum.ok) errors.maximumUsers = maximum.error;
  return { ok: false, errors };
}
