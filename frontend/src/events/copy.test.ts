import { describe, expect, it } from 'vitest';
import { EVENTS_COPY } from './copy';

/**
 * The texts of the match results screens, word for word as the user approved them at Gate A
 * (docs/design/match-results/handoff.md, section 10.1, 2026-12-08).
 */
describe('EVENTS_COPY: the match results texts (handoff 10.1)', () => {
  it.each([
    ['result.declare', EVENTS_COPY.result.declare, 'Declare winner'],
    ['result.change', EVENTS_COPY.result.change, 'Change result'],
    ['resultDialog.title', EVENTS_COPY.resultDialog.title, 'Declare winner'],
    ['resultDialog.none', EVENTS_COPY.resultDialog.none, 'No result'],
    ['resultDialog.submit', EVENTS_COPY.resultDialog.submit, 'Save result'],
    ['teams.winner', EVENTS_COPY.teams.winner, 'Winner'],
    ['reason.resultNotYet', EVENTS_COPY.reason.resultNotYet, 'You can declare the winner after the match time has passed.'],
    ['reason.drawBlocked', EVENTS_COPY.reason.drawBlocked, 'Clear the result to draw again.'],
    ['error.eventNotFinished', EVENTS_COPY.error.eventNotFinished, 'This match has not finished yet.'],
    ['error.noDraw', EVENTS_COPY.error.noDraw, 'Draw teams before you declare a winner.'],
    ['error.drawNotLatest', EVENTS_COPY.error.drawNotLatest, 'The teams have changed. Check them and declare the winner again.'],
    ['error.resultDeclaredDraw', EVENTS_COPY.error.resultDeclaredDraw, 'A winner has been declared. Clear the result to draw again.'],
    [
      'error.resultDeclaredTime',
      EVENTS_COPY.error.resultDeclaredTime,
      'A winner has been declared. Clear the result to change the time.',
    ],
    ['error.resultFailed', EVENTS_COPY.error.resultFailed, 'The result was not saved. Try again.'],
    ['notice.resultSaved', EVENTS_COPY.notice.resultSaved, 'Result saved.'],
    ['notice.resultCleared', EVENTS_COPY.notice.resultCleared, 'Result cleared.'],
    ['points.heading', EVENTS_COPY.points.heading, 'Points'],
    ['points.loading', EVENTS_COPY.points.loading, 'Loading points...'],
    ['points.errorTitle', EVENTS_COPY.points.errorTitle, 'The points could not be loaded.'],
  ])('%s is the approved text', (_key, text, approved) => {
    expect(text).toBe(approved);
  });
});

/**
 * The texts of the Points columns, word for word as the user approved them at Gate A
 * (docs/design/points-stats/handoff.md, section 10.1, 2026-12-11). They replace the row value
 * "{n} points" / "1 point" (P16, P17), which is no longer shown (points-stats REQ-PS033).
 */
describe('EVENTS_COPY: the points stats texts (points-stats handoff 10.1)', () => {
  it.each([
    ['points.columns.points', EVENTS_COPY.points.columns.points, 'Points'],
    ['points.columns.appearances', EVENTS_COPY.points.columns.appearances, 'Appearances'],
    ['points.columns.winRatio', EVENTS_COPY.points.columns.winRatio, 'Win ratio'],
    ['points.noRatio', EVENTS_COPY.points.noRatio, '–'],
    ['points.noAppearances', EVENTS_COPY.points.noAppearances, 'No appearances'],
  ])('%s is the approved text', (_key, text, approved) => {
    expect(text).toBe(approved);
  });

  it('points.noRatio is one en dash (U+2013), not a hyphen-minus or an em dash (REQ-PS023)', () => {
    expect([...EVENTS_COPY.points.noRatio].map((character) => character.codePointAt(0))).toEqual([0x2013]);
  });

  it.each([
    [58, '58%'],
    [0, '0%'],
    [7, '7%'],
    [100, '100%'],
  ])('points.percent(%i) is "%s": the digits, then "%", with no space (REQ-PS022)', (p, text) => {
    expect(EVENTS_COPY.points.percent(p)).toBe(text);
  });

  it('has exactly the approved keys: the row value "{n} points" is gone (P16, P17 retired, REQ-PS033)', () => {
    expect(Object.keys(EVENTS_COPY.points).sort()).toEqual([
      'columns',
      'errorTitle',
      'heading',
      'loading',
      'noAppearances',
      'noRatio',
      'percent',
    ]);
    expect(Object.keys(EVENTS_COPY.points.columns).sort()).toEqual(['appearances', 'points', 'winRatio']);
  });
});
