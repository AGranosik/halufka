import { isRecord } from '../api/guards';

/** The one-line notices of the login page (REQ-071), passed as navigation state. */
export type LoginNotice = 'session-ended' | 'password-changed';

export function loginNoticeState(notice: LoginNotice): { notice: LoginNotice } {
  return { notice };
}

/** History state is untrusted: anything but a known notice reads as none. */
export function readLoginNotice(state: unknown): LoginNotice | null {
  if (!isRecord(state)) return null;
  const { notice } = state;
  return notice === 'session-ended' || notice === 'password-changed' ? notice : null;
}
