/**
 * The time rules of the event screens. A time equal to now, to the minute, counts as past
 * (REQ-E014, REQ-E020, REQ-E024, REQ-E026). The server is the authority; these only decide
 * what the screen offers.
 */

const MINUTE_MS = 60_000;

/** True when the event time is not after the start of the current minute. */
export function hasPassed(startsAt: string, now: Date): boolean {
  const minuteStart = Math.floor(now.getTime() / MINUTE_MS) * MINUTE_MS;
  return Date.parse(startsAt) <= minuteStart;
}

/** True when every seat is taken (REQ-E018). */
export function isFull(seats: { participantCount: number; maximumUsers: number }): boolean {
  return seats.participantCount >= seats.maximumUsers;
}

/** The viewer's time zone name, for example "CET" (the time hint of the form). */
export function zoneNameOf(now: Date): string {
  const part = new Intl.DateTimeFormat('en-GB', { timeZoneName: 'short' })
    .formatToParts(now)
    .find((item) => item.type === 'timeZoneName');
  return part?.value ?? 'UTC';
}
