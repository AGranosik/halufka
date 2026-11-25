import { requestJson, requestNoContent, type ApiResult } from './client';
import { isBoolean, isRecord, isString, isUserId } from './guards';

/** The signed-in account as the API reports it. */
export type SessionUser = {
  id: number;
  login: string;
  name: string;
  surname: string;
  isAdmin: boolean;
};

export type LoginInput = { login: string; password: string };
export type RegisterInput = LoginInput & { name: string; surname: string };

function decodeSessionUser(value: unknown): SessionUser | undefined {
  if (!isRecord(value)) return undefined;
  const { id, login, name, surname, isAdmin } = value;
  if (!isUserId(id) || !isString(login) || !isString(name) || !isString(surname) || !isBoolean(isAdmin)) {
    return undefined;
  }
  return { id, login, name, surname, isAdmin };
}

/** Body of register, login and me: `{ user }`. */
function decodeUserBody(value: unknown): SessionUser | undefined {
  return isRecord(value) ? decodeSessionUser(value.user) : undefined;
}

/** Creates the account and starts the session (the user is logged in at once). */
export function register(input: RegisterInput): Promise<ApiResult<SessionUser>> {
  const { login, password, name, surname } = input;
  return requestJson('POST', '/api/v1/auth/register', decodeUserBody, { login, password, name, surname });
}

export function login(input: LoginInput): Promise<ApiResult<SessionUser>> {
  const { login: loginName, password } = input;
  return requestJson('POST', '/api/v1/auth/login', decodeUserBody, { login: loginName, password });
}

/** Ends the session on this device only. */
export function logout(): Promise<ApiResult<void>> {
  return requestNoContent('POST', '/api/v1/auth/logout');
}

/** The signed-in user, or a 401 api error when there is no valid session. */
export function me(): Promise<ApiResult<SessionUser>> {
  return requestJson('GET', '/api/v1/auth/me', decodeUserBody);
}
