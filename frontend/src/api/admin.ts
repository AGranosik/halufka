import { requestJson, requestNoContent, type ApiResult } from './client';
import { isBoolean, isRecord, isString, isTimestamp, isUserId } from './guards';

export type UserStatus = 'active' | 'deleted';

/** One row of the admin list. Deleted users are included (REQ-042). */
export type AdminUserSummary = {
  id: number;
  login: string;
  name: string;
  surname: string;
  status: UserStatus;
};

/** The admin view of one user. Never carries a password or a password hash (REQ-043). */
export type AdminUserDetail = AdminUserSummary & {
  registeredAt: string;
  /**
   * Whether a reset is open (REQ-069). Optional: GET /api/v1/admin/users/{id} does not send
   * it yet, and an absent value reads as "none open".
   */
  resetOpen?: boolean;
};

/** The one-time reset link, returned once when a reset is started (REQ-021). */
export type ResetLinkResult = { resetLink: string };

function decodeStatus(value: unknown): UserStatus | undefined {
  return value === 'active' || value === 'deleted' ? value : undefined;
}

function decodeSummary(value: unknown): AdminUserSummary | undefined {
  if (!isRecord(value)) return undefined;
  const { id, login, name, surname } = value;
  const status = decodeStatus(value.status);
  if (!isUserId(id) || !isString(login) || !isString(name) || !isString(surname) || status === undefined) {
    return undefined;
  }
  return { id, login, name, surname, status };
}

function decodeDetail(value: unknown): AdminUserDetail | undefined {
  if (!isRecord(value)) return undefined;
  const summary = decodeSummary(value);
  const { registeredAt, resetOpen } = value;
  if (summary === undefined || !isTimestamp(registeredAt)) return undefined;
  if (resetOpen === undefined) return { ...summary, registeredAt };
  return isBoolean(resetOpen) ? { ...summary, registeredAt, resetOpen } : undefined;
}

function decodeUserList(value: unknown): AdminUserSummary[] | undefined {
  if (!isRecord(value) || !Array.isArray(value.users)) return undefined;
  const users: AdminUserSummary[] = [];
  for (const item of value.users) {
    const user = decodeSummary(item);
    if (user === undefined) return undefined;
    users.push(user);
  }
  return users;
}

function decodeUserBody(value: unknown): AdminUserDetail | undefined {
  return isRecord(value) ? decodeDetail(value.user) : undefined;
}

function decodeResetLink(value: unknown): ResetLinkResult | undefined {
  if (!isRecord(value) || !isString(value.resetLink) || value.resetLink.length === 0) return undefined;
  return { resetLink: value.resetLink };
}

/** Every user, in no particular order (no search, sorting or paging: REQ-042). */
export function listUsers(): Promise<ApiResult<AdminUserSummary[]>> {
  return requestJson('GET', '/api/v1/admin/users', decodeUserList);
}

export function getUser(userId: number): Promise<ApiResult<AdminUserDetail>> {
  return requestJson('GET', `/api/v1/admin/users/${userId}`, decodeUserBody);
}

/** Starts a reset for the user (replacing any open one, REQ-048). The link is shown once. */
export function startPasswordReset(userId: number): Promise<ApiResult<ResetLinkResult>> {
  return requestJson('POST', `/api/v1/admin/users/${userId}/password-reset`, decodeResetLink);
}

export function cancelPasswordReset(userId: number): Promise<ApiResult<void>> {
  return requestNoContent('DELETE', `/api/v1/admin/users/${userId}/password-reset`);
}

/** Soft-deletes the user (REQ-020). */
export function deleteUser(userId: number): Promise<ApiResult<void>> {
  return requestNoContent('DELETE', `/api/v1/admin/users/${userId}`);
}
