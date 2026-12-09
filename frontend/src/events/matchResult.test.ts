import { describe, expect, it } from 'vitest';
import {
  canSave,
  choicesOf,
  drawControl,
  initialChoice,
  isFinished,
  outcomeOf,
  requestOf,
  resultControl,
  winnerOf,
  type ResultChoice,
} from './matchResult';
import {
  ANNA_CREATOR,
  BEN,
  FUTURE,
  NOW,
  PAST,
  drawOf,
  eventPage,
  footballMatch,
  resultOf,
  teamMember,
} from './testFixtures';

type PageOptions = Parameters<typeof eventPage>[0];

const DRAW = drawOf([teamMember(ANNA_CREATOR)], [teamMember(BEN)]);
const RESULT_A = resultOf('A');
const RESULT_B = resultOf('B', DRAW.id, 41);

/** A football match of the creator, Anna, with a draw, whose time has passed: the result control is enabled. */
const decidable = (options: PageOptions = {}) =>
  eventPage({
    isCreator: true,
    isParticipant: true,
    participants: [ANNA_CREATOR, BEN],
    kind: footballMatch(2),
    startsAt: PAST,
    latestDraw: DRAW,
    ...options,
  });

describe('isFinished (REQ-M012: the events past rule, events REQ-E014, REQ-E020)', () => {
  const START = '2026-12-03T10:00:00Z';

  it('is false before the start minute', () => {
    expect(isFinished(START, new Date('2026-12-03T09:59:59Z'))).toBe(false);
  });

  it('is true from the start minute: a time equal to now, to the minute, has passed', () => {
    expect(isFinished(START, new Date('2026-12-03T10:00:00Z'))).toBe(true);
    expect(isFinished(START, new Date('2026-12-03T10:00:59Z'))).toBe(true);
  });

  it('is true after the start time', () => {
    expect(isFinished(PAST, NOW)).toBe(true);
    expect(isFinished(FUTURE, NOW)).toBe(false);
  });
});

describe('resultControl (REQ-M060: the control of the Teams section)', () => {
  it('offers "Declare winner" to the creator of a finished match with a draw and no result', () => {
    expect(resultControl(decidable(), NOW)).toEqual({ kind: 'declare', finished: true });
  });

  it('offers "Change result" to the creator of a match with a current result', () => {
    expect(resultControl(decidable({ result: RESULT_A }), NOW)).toEqual({ kind: 'change', finished: true });
  });

  it('shows the control disabled (not finished) until the match time has passed', () => {
    expect(resultControl(decidable({ startsAt: FUTURE }), NOW)).toEqual({ kind: 'declare', finished: false });
  });

  it('enables the control at the start minute, as the server does (REQ-M012)', () => {
    expect(resultControl(decidable({ startsAt: '2026-12-03T10:00:00Z' }), NOW)).toEqual({ kind: 'declare', finished: true });
  });

  it('keeps "Change result" disabled when the browser clock is before the start time (clock skew, section 5)', () => {
    expect(resultControl(decidable({ startsAt: FUTURE, result: RESULT_A }), NOW)).toEqual({ kind: 'change', finished: false });
  });

  it('hides the control while the match has no draw (REQ-M060)', () => {
    expect(resultControl(decidable({ latestDraw: null }), NOW)).toEqual({ kind: 'hidden' });
  });

  it('hides the control from everyone but the event creator (events REQ-E068 rule A)', () => {
    expect(resultControl(decidable({ isCreator: false, result: RESULT_A }), NOW)).toEqual({ kind: 'hidden' });
  });

  it('hides the control on an event with no type (REQ-M002)', () => {
    expect(resultControl(eventPage({ isCreator: true, startsAt: PAST }), NOW)).toEqual({ kind: 'hidden' });
  });
});

describe('drawControl (REQ-M022, event-types REQ-T043: Draw teams and Draw again)', () => {
  it('offers "Draw teams" to the creator before the first draw', () => {
    expect(drawControl(decidable({ latestDraw: null }))).toEqual({ kind: 'draw' });
  });

  it('offers "Draw again" after a draw while there is no result', () => {
    expect(drawControl(decidable())).toEqual({ kind: 'draw_again', blockedByResult: false });
  });

  it('blocks "Draw again" while the match has a current result', () => {
    expect(drawControl(decidable({ result: RESULT_B }))).toEqual({ kind: 'draw_again', blockedByResult: true });
  });

  it('offers a draw whatever the time: only the result depends on the match time (event-types REQ-T023)', () => {
    expect(drawControl(decidable({ startsAt: FUTURE }))).toEqual({ kind: 'draw_again', blockedByResult: false });
  });

  it('hides the draw control from everyone but the event creator', () => {
    expect(drawControl(decidable({ isCreator: false }))).toEqual({ kind: 'hidden' });
  });

  it('hides the draw control on an event with no type', () => {
    expect(drawControl(eventPage({ isCreator: true }))).toEqual({ kind: 'hidden' });
  });
});

describe('winnerOf (REQ-M062: the Winner badge, for every viewer)', () => {
  it.each([
    [RESULT_A, 'A'],
    [RESULT_B, 'B'],
  ] as const)('is the winning team of the current result %o', (result, team) => {
    expect(winnerOf(result)).toBe(team);
  });

  it('is null with no current result: no badge', () => {
    expect(winnerOf(null)).toBeNull();
  });
});

describe('the Declare winner dialog (REQ-M061)', () => {
  it('offers Team A and Team B when the match has no result', () => {
    expect(choicesOf(null)).toEqual(['A', 'B']);
  });

  it('also offers No result, which clears it, when the match has a result', () => {
    expect(choicesOf(RESULT_A)).toEqual(['A', 'B', 'none']);
  });

  it('opens with nothing chosen when there is no result', () => {
    expect(initialChoice(null)).toBeNull();
  });

  it('opens with the current team chosen when there is a result', () => {
    expect(initialChoice(RESULT_B)).toBe('B');
  });

  it('keeps Save result disabled while no choice is made (REQ-M061, OQ-M16 (a))', () => {
    expect(canSave(null, null)).toBe(false);
  });

  it.each<ResultChoice>(['A', 'B'])('enables Save result when team %s is chosen', (choice) => {
    expect(canSave(choice, null)).toBe(true);
  });

  it('enables Save result for the current team, which changes nothing (REQ-M032)', () => {
    expect(canSave('A', RESULT_A)).toBe(true);
  });

  it('enables Save result for No result when there is a result to clear', () => {
    expect(canSave('none', RESULT_A)).toBe(true);
  });

  it('does not save No result once the page shows no result: it is not a choice any more', () => {
    expect(canSave('none', null)).toBe(false);
  });

  it.each([
    ['A', 'A'],
    ['B', 'B'],
  ] as const)('sends team %s with the ID of the latest draw', (choice, team) => {
    expect(requestOf(choice, DRAW)).toEqual({ drawId: DRAW.id, winningTeam: team });
  });

  it('sends winningTeam null with the ID of the latest draw for No result (a clear)', () => {
    expect(requestOf('none', drawOf([], [], 15))).toEqual({ drawId: 15, winningTeam: null });
  });
});

describe('outcomeOf (REQ-M063: the notice after Save result)', () => {
  it('is saved after a declaration', () => {
    expect(outcomeOf(null, RESULT_A)).toBe('saved');
  });

  it('is saved after a change to the other team: the answer has a new result ID', () => {
    expect(outcomeOf(RESULT_A, RESULT_B)).toBe('saved');
  });

  it('is cleared after a clear', () => {
    expect(outcomeOf(RESULT_A, null)).toBe('cleared');
  });

  it('is unchanged when the answer has the result ID the page had (REQ-M032): no notice', () => {
    expect(outcomeOf(RESULT_A, { ...RESULT_A })).toBe('unchanged');
  });

  it('is unchanged when there was no result before and none after: no notice', () => {
    expect(outcomeOf(null, null)).toBe('unchanged');
  });
});
