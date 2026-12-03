import { describe, expect, it } from 'vitest';
import {
  checkEventForm,
  checkEventName,
  checkMaximumUsers,
  checkStartsAt,
  formatEventTime,
  toLocalInputValue,
} from './eventForm';

/** 3 December 2026, 10:00:30 in the local time zone, so "now" to the minute is 10:00. */
const NOW = new Date(2026, 11, 3, 10, 0, 30);

/** The API form of a local time: RFC 3339, UTC, 'Z', minute precision (section 7.4). */
const utc = (date: Date): string => date.toISOString().replace('.000Z', 'Z');

describe('checkEventName (REQ-E008, the room name rules)', () => {
  it('accepts a name and trims and collapses its spaces', () => {
    expect(checkEventName('  Padel   night ')).toEqual({ ok: true, name: 'Padel night' });
  });

  it('turns a typographic apostrophe into the ASCII one', () => {
    expect(checkEventName('Anna’s quiz')).toEqual({ ok: true, name: "Anna's quiz" });
  });

  it('refuses an empty name', () => {
    expect(checkEventName('   ')).toEqual({ ok: false, error: 'empty', count: 0 });
  });

  it('accepts 50 characters and refuses 51', () => {
    expect(checkEventName('a'.repeat(50))).toMatchObject({ ok: true });
    expect(checkEventName('a'.repeat(51))).toEqual({ ok: false, error: 'too_long', count: 51 });
  });

  it('refuses a character outside the room name rules', () => {
    expect(checkEventName('Padel <3')).toEqual({ ok: false, error: 'characters', count: 8 });
  });
});

describe('checkMaximumUsers (REQ-E013)', () => {
  it('accepts the bounds 2 and 50 and returns the number', () => {
    expect(checkMaximumUsers('2')).toEqual({ ok: true, value: 2 });
    expect(checkMaximumUsers('50')).toEqual({ ok: true, value: 50 });
    expect(checkMaximumUsers(' 4 ')).toEqual({ ok: true, value: 4 });
  });

  it.each(['', '1', '51', '3.5', '1e1', 'four', '-2'])('refuses %j', (raw) => {
    expect(checkMaximumUsers(raw)).toEqual({ ok: false, error: 'invalid' });
  });
});

describe('checkStartsAt (REQ-E010, REQ-E014)', () => {
  it('asks for a time when none is given', () => {
    expect(checkStartsAt('', NOW)).toEqual({ ok: false, error: 'missing' });
  });

  it('refuses a date that does not exist', () => {
    expect(checkStartsAt('2026-02-31T10:00', NOW)).toEqual({ ok: false, error: 'invalid' });
  });

  it('refuses a time before now', () => {
    expect(checkStartsAt('2026-12-03T09:59', NOW)).toEqual({ ok: false, error: 'past' });
  });

  it('counts a time equal to now, to the minute, as past', () => {
    expect(checkStartsAt('2026-12-03T10:00', NOW)).toEqual({ ok: false, error: 'past' });
  });

  it('sends the next minute in UTC with Z and minute precision', () => {
    const expected = utc(new Date(2026, 11, 3, 10, 1));
    expect(expected).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:00Z$/);
    expect(checkStartsAt('2026-12-03T10:01', NOW)).toEqual({ ok: true, startsAt: expected });
  });

  it('does not check the past when the stored time is kept', () => {
    const stored = utc(new Date(2026, 11, 1, 10, 0));
    expect(checkStartsAt('2026-12-01T10:00', NOW, stored)).toEqual({ ok: true, startsAt: stored });
  });

  it('checks the past when the time has changed from the stored one', () => {
    const stored = utc(new Date(2026, 11, 7, 14, 30));
    expect(checkStartsAt('2026-12-01T10:00', NOW, stored)).toEqual({ ok: false, error: 'past' });
  });
});

describe('time values for the form and the page', () => {
  it('turns a stored time into the form value, and that value back into the same time', () => {
    const stored = '2026-12-07T14:30:00Z';
    const local = toLocalInputValue(stored);
    expect(local).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/);
    expect(checkStartsAt(local, NOW)).toEqual({ ok: true, startsAt: stored });
  });

  it('shows a time in the rooms date format with the zone', () => {
    expect(formatEventTime('2026-12-07T12:00:00Z')).toMatch(/ December 2026, \d{2}:\d{2} \S+$/);
  });
});

describe('checkEventForm', () => {
  it('returns the draft with the name normalised, the time in UTC and the maximum as a number', () => {
    expect(
      checkEventForm({ name: ' Padel  night ', startsAt: '2026-12-03T10:01', maximumUsers: '4' }, { now: NOW }),
    ).toEqual({
      ok: true,
      draft: { name: 'Padel night', startsAt: utc(new Date(2026, 11, 3, 10, 1)), maximumUsers: 4 },
    });
  });

  it('reports every wrong field, not only the first one', () => {
    expect(checkEventForm({ name: '', startsAt: '2026-12-03T09:00', maximumUsers: '1' }, { now: NOW })).toEqual({
      ok: false,
      errors: { name: { error: 'empty', count: 0 }, startsAt: 'past', maximumUsers: 'invalid' },
    });
  });

  it('reports a missing time', () => {
    expect(checkEventForm({ name: 'Padel', startsAt: '', maximumUsers: '4' }, { now: NOW })).toEqual({
      ok: false,
      errors: { startsAt: 'missing' },
    });
  });

  it('keeps an edit whose time is unchanged even when that time has passed, and still checks the rest', () => {
    const stored = utc(new Date(2026, 11, 1, 10, 0));
    expect(
      checkEventForm(
        { name: 'Padel', startsAt: '2026-12-01T10:00', maximumUsers: '4' },
        { now: NOW, storedStartsAt: stored },
      ),
    ).toEqual({ ok: true, draft: { name: 'Padel', startsAt: stored, maximumUsers: 4 } });

    expect(
      checkEventForm(
        { name: '', startsAt: '2026-12-01T10:00', maximumUsers: '4' },
        { now: NOW, storedStartsAt: stored },
      ),
    ).toEqual({ ok: false, errors: { name: { error: 'empty', count: 0 } } });
  });
});
