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

  it.each([
    [0, '0 points'],
    [1, '1 point'],
    [2, '2 points'],
    [12, '12 points'],
  ])('points.value(%i) is "%s": the singular for 1 only, the plural for 0 (03 state 3)', (n, text) => {
    expect(EVENTS_COPY.points.value(n)).toBe(text);
  });
});
