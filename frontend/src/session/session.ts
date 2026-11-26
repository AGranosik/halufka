import { queryOptions, type QueryClient } from '@tanstack/react-query';
import { logout, me, type SessionUser } from '../api/auth';
import { ApiRequestError, unwrap } from '../api/client';

/**
 * The session as the UI knows it, kept in the query cache. `ended` is true only when a
 * session that was signed in here stopped being valid (REQ-072), not for a plain visitor.
 */
export type Session = { status: 'signed-in'; user: SessionUser } | { status: 'signed-out'; ended: boolean };

export const SESSION_QUERY_KEY = ['session'] as const;

/** The API answer for "no valid session". A failed login is also 401, with another code. */
export function isSessionRefusal(error: unknown): boolean {
  if (!(error instanceof ApiRequestError)) return false;
  const { apiError } = error;
  return apiError.kind === 'api' && apiError.status === 401 && apiError.code === 'unauthenticated';
}

/** Drops everything that was read or sent under a session, except the session entry itself. */
function clearSessionData(client: QueryClient): void {
  client.removeQueries({ predicate: (query) => query.queryKey[0] !== SESSION_QUERY_KEY[0] });
  client.getMutationCache().clear();
}

function holdSession(client: QueryClient, session: Session): void {
  client.setQueryData<Session>(SESSION_QUERY_KEY, session);
}

/** After register or login: forget any earlier account, then hold the new user. */
export async function startSession(client: QueryClient, user: SessionUser): Promise<void> {
  // A check that is still in flight was sent without the new cookie; its answer is stale.
  await client.cancelQueries({ queryKey: SESSION_QUERY_KEY });
  clearSessionData(client);
  holdSession(client, { status: 'signed-in', user });
}

/**
 * Clients with a logout that has not been answered yet. Until it is, only that answer decides
 * how the session ends: another request may find the session gone because the logout got there
 * first, and that is not news to the person who asked for it.
 */
const loggingOut = new WeakSet<QueryClient>();

/**
 * The user's own logout (REQ-014): the session ends without the "session ended" notice, and
 * nothing read under it is kept. Throws, with the session untouched, when the API does not
 * confirm it. A 401 then goes the way of any other: the session had ended without being asked.
 */
export async function logOut(client: QueryClient): Promise<void> {
  loggingOut.add(client);
  try {
    unwrap(await logout());
    await client.cancelQueries({ queryKey: SESSION_QUERY_KEY });
    clearSessionData(client);
    holdSession(client, { status: 'signed-out', ended: false });
  } finally {
    loggingOut.delete(client);
  }
}

/**
 * For a session that the API no longer accepts. Does nothing when nobody is signed in, or
 * while a logout is waiting for its answer.
 */
export async function endSession(client: QueryClient): Promise<void> {
  if (loggingOut.has(client)) return;
  if (client.getQueryData<Session>(SESSION_QUERY_KEY)?.status !== 'signed-in') return;
  clearSessionData(client);
  await client.cancelQueries({ queryKey: SESSION_QUERY_KEY });
  holdSession(client, { status: 'signed-out', ended: true });
}

async function fetchSession(client: QueryClient): Promise<Session> {
  const result = await me();
  const previous = client.getQueryData<Session>(SESSION_QUERY_KEY);
  if (result.ok) {
    if (previous?.status === 'signed-in' && previous.user.id !== result.data.id) clearSessionData(client);
    return { status: 'signed-in', user: result.data };
  }
  const error = new ApiRequestError(result.error);
  if (!isSessionRefusal(error)) throw error;
  if (previous !== undefined && loggingOut.has(client)) return previous;
  const ended = previous?.status === 'signed-in';
  if (ended) clearSessionData(client);
  return { status: 'signed-out', ended };
}

export const sessionQueryOptions = queryOptions({
  queryKey: SESSION_QUERY_KEY,
  queryFn: ({ client }) => fetchSession(client),
});
