import { describe, expect, it } from 'vitest';
import {
  MAX_TEAM_SIZE,
  MIN_TEAM_SIZE,
  checkEventForm,
  checkEventName,
  checkMaximumUsers,
  checkStartsAt,
  checkTeamSize,
  clearFieldError,
  firstErrorField,
  formatEventTime,
  toEventChanges,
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

describe('checkTeamSize (REQ-T015 to REQ-T018)', () => {
  it('allows an even whole number from 2 to 50', () => {
    expect(MIN_TEAM_SIZE).toBe(2);
    expect(MAX_TEAM_SIZE).toBe(50);
    expect(checkTeamSize('2', 50)).toEqual({ ok: true, value: 2 });
    expect(checkTeamSize('10', 50)).toEqual({ ok: true, value: 10 });
    expect(checkTeamSize('50', 50)).toEqual({ ok: true, value: 50 });
    expect(checkTeamSize(' 4 ', 4)).toEqual({ ok: true, value: 4 });
  });

  it.each(['', '   '])('asks for a team size when none is given (%j)', (raw) => {
    expect(checkTeamSize(raw, 10)).toEqual({ ok: false, error: 'missing' });
  });

  it.each(['0', '1', '3', '49', '51', '52', '-2', '2.5', '4.0', '1e1', 'four', '4 4'])(
    'refuses %j: not an even whole number from 2 to 50',
    (raw) => {
      expect(checkTeamSize(raw, 50)).toEqual({ ok: false, error: 'invalid' });
    },
  );

  it('refuses a team size above the maximum users, and allows one equal to it', () => {
    expect(checkTeamSize('6', 4)).toEqual({ ok: false, error: 'above_maximum' });
    expect(checkTeamSize('4', 4)).toEqual({ ok: true, value: 4 });
  });

  it('reports a value that is not allowed before a value above the maximum', () => {
    expect(checkTeamSize('51', 4)).toEqual({ ok: false, error: 'invalid' });
    expect(checkTeamSize('5', 4)).toEqual({ ok: false, error: 'invalid' });
  });

  it('checks only its own rules when there is no valid maximum to compare with', () => {
    expect(checkTeamSize('50', null)).toEqual({ ok: true, value: 50 });
    expect(checkTeamSize('3', null)).toEqual({ ok: false, error: 'invalid' });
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
      draft: { name: 'Padel night', startsAt: utc(new Date(2026, 11, 3, 10, 1)), maximumUsers: 4, type: null },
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
    ).toEqual({ ok: true, draft: { name: 'Padel', startsAt: stored, maximumUsers: 4, type: null } });

    expect(
      checkEventForm(
        { name: '', startsAt: '2026-12-01T10:00', maximumUsers: '4' },
        { now: NOW, storedStartsAt: stored },
      ),
    ).toEqual({ ok: false, errors: { name: { error: 'empty', count: 0 } } });
  });
});

describe('checkEventForm with the event type (REQ-T040, REQ-T046)', () => {
  const VALUES = { name: 'Five a side', startsAt: '2026-12-03T10:01', maximumUsers: '12' };
  const STARTS_AT = utc(new Date(2026, 11, 3, 10, 1));

  it('returns a draft with no type and no team size when no type is chosen', () => {
    const checked = checkEventForm(VALUES, { now: NOW }, { type: null });
    expect(checked).toEqual({
      ok: true,
      draft: { name: 'Five a side', startsAt: STARTS_AT, maximumUsers: 12, type: null },
    });
    expect(checked.ok && 'teamSize' in checked.draft).toBe(false);
  });

  it('returns a football match draft with the team size as a number', () => {
    expect(checkEventForm(VALUES, { now: NOW }, { type: 'football_match', teamSize: ' 10 ' })).toEqual({
      ok: true,
      draft: { name: 'Five a side', startsAt: STARTS_AT, maximumUsers: 12, type: 'football_match', teamSize: 10 },
    });
  });

  it('reports a missing team size together with the other wrong fields', () => {
    expect(
      checkEventForm({ ...VALUES, name: '' }, { now: NOW }, { type: 'football_match', teamSize: '' }),
    ).toEqual({ ok: false, errors: { name: { error: 'empty', count: 0 }, teamSize: 'missing' } });
  });

  it('reports a team size that is not allowed', () => {
    expect(checkEventForm(VALUES, { now: NOW }, { type: 'football_match', teamSize: '7' })).toEqual({
      ok: false,
      errors: { teamSize: 'invalid' },
    });
  });

  it('compares the team size with the maximum as typed in the same form', () => {
    expect(
      checkEventForm({ ...VALUES, maximumUsers: '4' }, { now: NOW }, { type: 'football_match', teamSize: '6' }),
    ).toEqual({ ok: false, errors: { teamSize: 'above_maximum' } });
  });

  it('checks the team size on its own rules only while the maximum is wrong', () => {
    expect(
      checkEventForm({ ...VALUES, maximumUsers: '60' }, { now: NOW }, { type: 'football_match', teamSize: '50' }),
    ).toEqual({ ok: false, errors: { maximumUsers: 'invalid' } });
  });

  it('ignores the team size field while no type is chosen', () => {
    expect(checkEventForm({ ...VALUES, maximumUsers: '60' }, { now: NOW }, { type: null })).toEqual({
      ok: false,
      errors: { maximumUsers: 'invalid' },
    });
  });

  it('keeps the past-time rule of an edit for a football match whose stored time has passed', () => {
    const stored = utc(new Date(2026, 11, 1, 10, 0));
    expect(
      checkEventForm(
        { ...VALUES, startsAt: '2026-12-01T10:00' },
        { now: NOW, storedStartsAt: stored },
        { type: 'football_match', teamSize: '2' },
      ),
    ).toEqual({
      ok: true,
      draft: { name: 'Five a side', startsAt: stored, maximumUsers: 12, type: 'football_match', teamSize: 2 },
    });
  });
});

describe('toEventChanges (EV4, REQ-T019, REQ-T051)', () => {
  const FIELDS = { name: 'Padel', startsAt: '2026-12-07T14:30:00Z', maximumUsers: 4 };

  it('sends the fields of an event with no type, and neither a type nor a team size', () => {
    const changes = toEventChanges({ ...FIELDS, type: null });
    expect(changes).toEqual(FIELDS);
    expect(Object.keys(changes)).toEqual(['name', 'startsAt', 'maximumUsers']);
  });

  it('sends the team size of a football match, and no type', () => {
    const changes = toEventChanges({ ...FIELDS, type: 'football_match', teamSize: 2 });
    expect(changes).toEqual({ ...FIELDS, teamSize: 2 });
    expect(Object.keys(changes)).toEqual(['name', 'startsAt', 'maximumUsers', 'teamSize']);
  });
});

describe('clearFieldError (REQ-E075, U5)', () => {
  it('drops the error of the field that changed and keeps the others', () => {
    expect(clearFieldError({ name: { error: 'empty', count: 0 }, startsAt: 'past' }, 'name')).toEqual({ startsAt: 'past' });
  });

  it('does not change the errors it is given', () => {
    const errors = { startsAt: 'past' as const };
    clearFieldError(errors, 'startsAt');
    expect(errors).toEqual({ startsAt: 'past' });
  });

  it('drops a team size above the maximum when the maximum changes, because either field can fix it', () => {
    expect(clearFieldError({ maximumUsers: 'invalid', teamSize: 'above_maximum' }, 'maximumUsers')).toEqual({});
    expect(clearFieldError({ teamSize: 'above_maximum' }, 'maximumUsers')).toEqual({});
  });

  it('keeps the team size errors of its own rules when the maximum changes', () => {
    expect(clearFieldError({ maximumUsers: 'invalid', teamSize: 'missing' }, 'maximumUsers')).toEqual({ teamSize: 'missing' });
    expect(clearFieldError({ teamSize: 'invalid' }, 'maximumUsers')).toEqual({ teamSize: 'invalid' });
  });

  it('drops every team size error when the team size changes', () => {
    expect(clearFieldError({ teamSize: 'above_maximum', name: { error: 'empty', count: 0 } }, 'teamSize')).toEqual({
      name: { error: 'empty', count: 0 },
    });
  });
});

describe('firstErrorField (the focus after a submit with errors)', () => {
  it('follows the order of the form: name, date and time, maximum users, team size', () => {
    const all = { name: { error: 'empty', count: 0 }, startsAt: 'past', maximumUsers: 'invalid', teamSize: 'missing' } as const;
    expect(firstErrorField(all)).toBe('name');
    expect(firstErrorField({ startsAt: 'missing', maximumUsers: 'invalid', teamSize: 'missing' })).toBe('startsAt');
    expect(firstErrorField({ maximumUsers: 'invalid', teamSize: 'invalid' })).toBe('maximumUsers');
    expect(firstErrorField({ teamSize: 'above_maximum' })).toBe('teamSize');
  });

  it('gives nothing when no field has an error', () => {
    expect(firstErrorField({})).toBeUndefined();
  });
});
