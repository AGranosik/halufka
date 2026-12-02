import { ApiRequestError } from '../api/client';
import { ROOMS_COPY } from './copy';

/**
 * What went wrong with a rooms request, for the screen to show (section 7.2 codes). Errors that
 * end the session (401) are `session`: the session guard takes the user to the login page.
 */
export type Failure =
  | 'session'
  | 'validation'
  | 'invalid'
  | 'room_full'
  | 'room_limit'
  | 'rate_limited'
  | 'not_found'
  | 'not_creator'
  | 'creator_cannot_leave'
  | 'cannot_remove_creator'
  | 'origin'
  | 'network'
  | 'server';

const CODES: Partial<Record<string, Failure>> = {
  unauthenticated: 'session',
  validation_failed: 'validation',
  invitation_not_valid: 'invalid',
  room_full: 'room_full',
  room_limit_reached: 'room_limit',
  not_found: 'not_found',
  not_creator: 'not_creator',
  creator_cannot_leave: 'creator_cannot_leave',
  cannot_remove_creator: 'cannot_remove_creator',
  origin_forbidden: 'origin',
};

export function failureOf(error: unknown): Failure {
  if (!(error instanceof ApiRequestError)) return 'server';
  const { apiError } = error;
  if (apiError.kind === 'network') return 'network';
  if (apiError.kind === 'rate_limited') return 'rate_limited';
  if (apiError.kind === 'api') return CODES[apiError.code] ?? 'server';
  return 'server';
}

/** The failure of a mutation (TanStack Query state), or null when the change did not fail. */
export function failureOfChange(state: { isError: boolean; error: unknown }): Failure | null {
  return state.isError ? failureOf(state.error) : null;
}

/** The text of a failure that is shown as an alert with a retry (common.error texts). */
export function failureText(failure: Failure): string {
  if (failure === 'network') return ROOMS_COPY.common.network;
  if (failure === 'origin') return ROOMS_COPY.common.origin;
  return ROOMS_COPY.common.server;
}

/**
 * The text of a change that did not happen, shown in its dialog or on its page (REQ-R056). The
 * refusals with their own text keep it; every other failure says that nothing changed.
 */
export function changeFailureText(failure: Failure): string {
  if (failure === 'not_creator') return ROOMS_COPY.common.notCreator;
  if (failure === 'creator_cannot_leave') return ROOMS_COPY.common.creatorCannotLeave;
  if (failure === 'cannot_remove_creator') return ROOMS_COPY.common.cannotRemoveCreator;
  if (failure === 'origin') return ROOMS_COPY.common.origin;
  return ROOMS_COPY.common.multiStep;
}
