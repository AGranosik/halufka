import { ApiRequestError } from '../api/client';

/**
 * What a failed login or registration means for the form, keyed on status and code.
 * The backend message texts are never shown. `invalid` is a 400: sending the same
 * values again cannot succeed.
 */
export type LoginFailure = 'wrong_details' | 'rate_limited' | 'generic';
export type RegisterFailure = 'login_taken' | 'name_taken' | 'rate_limited' | 'invalid' | 'generic';

function matches(error: Error, status: number, code: string): boolean {
  if (!(error instanceof ApiRequestError)) return false;
  const { apiError } = error;
  return apiError.kind === 'api' && apiError.status === status && apiError.code === code;
}

function isRateLimited(error: Error): boolean {
  return error instanceof ApiRequestError && error.apiError.kind === 'rate_limited';
}

export type ResetFailure = 'link_invalid' | 'wrong_details' | 'rate_limited' | 'invalid' | 'generic';

/**
 * A failed reset check or completion. The 400 of completion names no field; the password rules
 * are applied before sending, so what is left of `invalid` is "same as the current one".
 */
export function resetFailure(error: Error | null): ResetFailure | null {
  if (error === null) return null;
  if (isRateLimited(error)) return 'rate_limited';
  if (matches(error, 404, 'not_found')) return 'link_invalid';
  if (matches(error, 401, 'invalid_credentials')) return 'wrong_details';
  return matches(error, 400, 'validation_failed') ? 'invalid' : 'generic';
}

/** An admin action on a user that is gone: nothing is shown for it (REQ-045). */
export function isUserGone(error: Error | null): boolean {
  return error !== null && matches(error, 404, 'not_found');
}

export function loginFailure(error: Error | null): LoginFailure | null {
  if (error === null) return null;
  if (isRateLimited(error)) return 'rate_limited';
  return matches(error, 401, 'invalid_credentials') ? 'wrong_details' : 'generic';
}

export function registerFailure(error: Error | null): RegisterFailure | null {
  if (error === null) return null;
  if (isRateLimited(error)) return 'rate_limited';
  if (matches(error, 409, 'login_taken')) return 'login_taken';
  if (matches(error, 409, 'name_taken')) return 'name_taken';
  return matches(error, 400, 'validation_failed') ? 'invalid' : 'generic';
}
