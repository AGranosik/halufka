import { describe, expect, it } from 'vitest';
import type { EventFailure } from './failures';
import { drawFailureText, resultFailureText, teamSizeErrorText } from './failureMessages';

const NETWORK = 'We could not reach the server. Check your connection, then try again.';
const ORIGIN = 'This request was blocked. Reload the page and try again.';
const DRAW_FAILED = 'The teams were not drawn. Try again.';

describe('drawFailureText (event-types handoff 10.1, the draw dialog alert)', () => {
  it.each<[EventFailure, string]>([
    ['selected_not_participant', 'Someone you selected is no longer in the event. Check the list and draw again.'],
    ['not_creator', 'Only the creator of this event can do this.'],
    ['not_football_match', 'Teams can be drawn only for a football match.'],
    ['network', NETWORK],
    ['origin', ORIGIN],
    ['server', DRAW_FAILED],
    ['result_declared', 'A winner has been declared. Clear the result to draw again.'],
  ])('shows the text of %s', (failure, text) => {
    expect(drawFailureText(failure, false)).toBe(text);
  });

  it('says the team size has changed after a 400 whose re-read shows another team size (U4)', () => {
    expect(drawFailureText('validation', true)).toBe('The team size has changed. Check the list and draw again.');
  });

  it('says the teams were not drawn after a 400 whose re-read shows the same team size (U4)', () => {
    expect(drawFailureText('validation', false)).toBe(DRAW_FAILED);
  });

  it.each<EventFailure>(['event_full', 'event_passed', 'max_below_participants', 'creator_cannot_leave', 'cannot_remove_creator'])(
    'shows the draw failure for the code %s, which a draw does not have',
    (failure) => {
      expect(drawFailureText(failure, false)).toBe(DRAW_FAILED);
    },
  );

  it('shows no alert for a 404, because the dialog closes and the page is read again (F-E7)', () => {
    expect(drawFailureText('not_found', false)).toBeNull();
  });

  it('shows no alert for a 401, because the session guard opens the login page', () => {
    expect(drawFailureText('session', false)).toBeNull();
  });

  it('uses the team size change only for a 400', () => {
    expect(drawFailureText('server', true)).toBe(DRAW_FAILED);
    expect(drawFailureText('network', true)).toBe(NETWORK);
  });
});

describe('teamSizeErrorText (REQ-T040, REQ-T046, spec 7.3)', () => {
  it.each([
    ['missing', 'Enter the team size.'],
    ['invalid', 'Enter an even number from 2 to 50.'],
    ['above_maximum', 'The team size cannot be more than the maximum users.'],
  ] as const)('shows the text of the check %s on the field', (error, text) => {
    expect(teamSizeErrorText(error)).toBe(text);
  });
});

describe('resultFailureText (match-results handoff 10.2, the alert of the Declare winner dialog)', () => {
  const RESULT_FAILED = 'The result was not saved. Try again.';

  it.each<[EventFailure, string]>([
    ['origin', ORIGIN],
    ['not_creator', 'Only the creator of this event can do this.'],
    ['not_football_match', RESULT_FAILED],
    ['validation', RESULT_FAILED],
    ['event_not_finished', 'This match has not finished yet.'],
    ['no_draw', 'Draw teams before you declare a winner.'],
    ['draw_not_latest', 'The teams have changed. Check them and declare the winner again.'],
    ['network', NETWORK],
    ['server', RESULT_FAILED],
  ])('shows the text of %s', (failure, text) => {
    expect(resultFailureText(failure)).toBe(text);
  });

  it.each<EventFailure>([
    'event_full',
    'event_passed',
    'max_below_participants',
    'creator_cannot_leave',
    'cannot_remove_creator',
    'selected_not_participant',
    'result_declared',
  ])('shows the result failure for the code %s, which EV10 does not have', (failure) => {
    expect(resultFailureText(failure)).toBe(RESULT_FAILED);
  });

  it('shows no alert for a 404, because the dialog closes and the page is read again (F-E7)', () => {
    expect(resultFailureText('not_found')).toBeNull();
  });

  it('shows no alert for a 401, because the session guard opens the login page', () => {
    expect(resultFailureText('session')).toBeNull();
  });
});
