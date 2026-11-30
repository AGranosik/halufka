import type { ReactElement } from 'react';
import { Navigate, useLocation } from 'react-router';
import { RequireSession } from '../session/RequireSession';
import { PATHS } from './paths';

/**
 * The root path. With a fragment it is the join page of an invitation link, behind the session
 * guard, and the fragment is kept through the login (REQ-R008, REQ-R050). Without one it goes to
 * the login page, as before.
 */
export function RootRoute(): ReactElement {
  const { hash } = useLocation();
  if (hash === '') return <Navigate to={PATHS.login} replace />;
  return <RequireSession access="user" keepFragment />;
}
