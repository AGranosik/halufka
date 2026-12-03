import { ApiRequestError } from '../api/client';

/**
 * What went wrong with an events request, for the screen to show (section 7.2a codes). A 401 is
 * `session`: the session guard takes the user to the login page. The texts are the screens' job.
 */
export type EventFailure =
  | 'session'
  | 'validation'
  | 'not_found'
  | 'not_creator'
  | 'creator_cannot_leave'
  | 'cannot_remove_creator'
  | 'event_full'
  | 'event_passed'
  | 'max_below_participants'
  | 'origin'
  | 'network'
  | 'server';

/** A Map, so that a code such as "constructor" is not found on Object.prototype. */
const CODES = new Map<string, EventFailure>([
  ['unauthenticated', 'session'],
  ['validation_failed', 'validation'],
  ['not_found', 'not_found'],
  ['not_creator', 'not_creator'],
  ['creator_cannot_leave', 'creator_cannot_leave'],
  ['cannot_remove_creator', 'cannot_remove_creator'],
  ['event_full', 'event_full'],
  ['event_passed', 'event_passed'],
  ['max_below_participants', 'max_below_participants'],
  ['origin_forbidden', 'origin'],
]);

export function failureOf(error: unknown): EventFailure {
  if (!(error instanceof ApiRequestError)) return 'server';
  const { apiError } = error;
  if (apiError.kind === 'network') return 'network';
  if (apiError.kind === 'api') return CODES.get(apiError.code) ?? 'server';
  return 'server';
}
