import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useMemo, useState, type ReactElement } from 'react';
import { Navigate, Outlet, useLocation } from 'react-router';
import { invitationLink, keptLinkTo, NO_LINK } from '../app/invitationLink';
import { loginNoticeState } from '../app/loginNotice';
import { PATHS } from '../app/paths';
import { GenericError } from '../components/GenericError';
import { Screen } from '../components/Screen';
import { SESSION_QUERY_KEY, sessionQueryOptions } from './session';
import { SessionCheckHoldContext, type SessionCheckHold } from './sessionCheckHold';

type RequireSessionProps = {
  /** `admin` also turns away a signed-in user who is not the admin (REQ-019). */
  access: 'user' | 'admin';
  /**
   * The login page gets this address's fragment too, so an invitation token survives the login
   * (REQ-008, REQ-050). Off for every other page.
   */
  keepFragment?: boolean;
};

/** The checks the browser would start by itself, switched off while held. */
const NO_UNASKED_CHECKS = { refetchOnWindowFocus: false, refetchOnReconnect: false } as const;

/**
 * Layout route that lets its children render only with a session from GET /auth/me.
 * The session user reaches the pages through the outlet context (useSessionUser).
 */
export function RequireSession({ access, keepFragment = false }: RequireSessionProps): ReactElement {
  const client = useQueryClient();
  const location = useLocation();
  const address = location.key;
  // The history entry on which the checks are held (see sessionCheckHold).
  const [heldAt, setHeldAt] = useState<string | null>(null);
  const { data, isFetching, isError, refetch } = useQuery({
    ...sessionQueryOptions,
    ...(heldAt === address ? NO_UNASKED_CHECKS : {}),
  });
  const sessionCheck = useMemo<SessionCheckHold>(
    () => ({
      hold: () => {
        setHeldAt(address);
        return client.refetchQueries({ queryKey: SESSION_QUERY_KEY }, { cancelRefetch: false });
      },
      release: () => setHeldAt(null),
    }),
    [client, address],
  );

  // A known user stays on screen while the session is checked again in the background.
  if (data?.status === 'signed-in') {
    if (access === 'admin' && !data.user.isAdmin) return <Navigate to={PATHS.login} replace />;
    return (
      <SessionCheckHoldContext value={sessionCheck}>
        <Outlet context={data.user} />
      </SessionCheckHoldContext>
    );
  }
  if (isFetching) {
    return (
      <Screen>
        <section className="card" aria-busy="true">
          <span className="skeleton skeleton--title" />
        </section>
      </Screen>
    );
  }
  if (isError || data === undefined) {
    return (
      <Screen>
        <GenericError onRetry={() => void refetch()} />
      </Screen>
    );
  }
  const link = keepFragment ? invitationLink(location) : NO_LINK;
  const notice = data.ended ? loginNoticeState('session-ended') : null;
  return <Navigate to={keptLinkTo(PATHS.login, link)} replace state={notice} />;
}
