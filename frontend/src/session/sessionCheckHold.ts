import { createContext, useContext } from 'react';

/**
 * For the one case where a page must outlive the session that opened it: an admin who resets
 * their own account keeps the one-time link on screen until their next action (REQ-068).
 * A hold stops only the checks the browser starts by itself (window focus, network back). A
 * request the person makes still ends the session on a 401, and moving to another address
 * ends the hold.
 */
export type SessionCheckHold = {
  /** Holds, and resolves once a check that was under way (or a last one) has been answered. */
  hold: () => Promise<void>;
  release: () => void;
};

export const SessionCheckHoldContext = createContext<SessionCheckHold | null>(null);

/** Only for pages rendered inside RequireSession. */
export function useSessionCheckHold(): SessionCheckHold {
  const value = useContext(SessionCheckHoldContext);
  if (value === null) throw new Error('useSessionCheckHold needs RequireSession above it');
  return value;
}
