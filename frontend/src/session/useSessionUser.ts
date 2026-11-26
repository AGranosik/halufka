import { useOutletContext } from 'react-router';
import type { SessionUser } from '../api/auth';

/** The signed-in user. Only for pages rendered inside RequireSession. */
export function useSessionUser(): SessionUser {
  return useOutletContext<SessionUser>();
}

/** For the page frame, which public screens use too: null outside RequireSession. */
export function useOptionalSessionUser(): SessionUser | null {
  return useOutletContext<SessionUser | null | undefined>() ?? null;
}
