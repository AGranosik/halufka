import { describe, expect, it } from 'vitest';
import type { EventFailure } from './failures';
import { drawFailureText, teamSizeErrorText } from './failureMessages';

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
