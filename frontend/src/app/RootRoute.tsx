import type { ReactElement } from 'react';
import { Navigate, useLocation } from 'react-router';
import { RequireSession } from '../session/RequireSession';
import { invitationLink } from './invitationLink';
import { PATHS } from './paths';

/**
 * The root path. With a fragment, or with the bare "/#", it is the join page of an invitation
 * link, behind the session guard; the link is kept through the login (REQ-R008, REQ-R050,
 * REQ-R032). Without one it goes to the login page, as before.
 */
export function RootRoute(): ReactElement {
  const link = invitationLink(useLocation());
  if (link.hash === '' && !link.bare) return <Navigate to={PATHS.login} replace />;
  return <RequireSession access="user" keepFragment />;
}
