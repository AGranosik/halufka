import { requestNoContent, type ApiResult } from './client';

/** The identity a user enters on the reset page (REQ-022). */
export type ResetIdentity = { login: string; name: string; surname: string };

/**
 * The one-time reset token is taken from the URL fragment by the reset page and sent in the
 * request body. It never goes in the path, so it stays out of server access logs.
 */
export type ResetCheckInput = ResetIdentity & { token: string };
export type ResetCompleteInput = ResetCheckInput & { password: string };

/** Confirms the token and the identity before the new-password step. 204 on success. */
export function checkPasswordReset(input: ResetCheckInput): Promise<ApiResult<void>> {
  const { token, login, name, surname } = input;
  return requestNoContent('POST', '/api/v1/password-resets/check', { token, login, name, surname });
}

/** Sets the new password and ends every session of the user. 204 on success. */
export function completePasswordReset(input: ResetCompleteInput): Promise<ApiResult<void>> {
  const { token, password, login, name, surname } = input;
  return requestNoContent('POST', '/api/v1/password-resets/complete', { token, password, login, name, surname });
}
