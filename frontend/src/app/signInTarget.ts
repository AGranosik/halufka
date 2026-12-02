import type { To } from 'react-router';
import { BARE_LINK, keptLinkTo } from './invitationLink';
import { PATHS } from './paths';

/**
 * Where a successful login or registration goes. A visitor who came from an invitation link goes
 * back to the join page with the same fragment, or with the bare mark of "/#" (REQ-R008). Anyone
 * else goes to the welcome page, as before (REQ-R008: the landing page is unchanged).
 */
export function signInTarget(hash: string, bare = false): To {
  if (bare) return keptLinkTo(PATHS.root, BARE_LINK);
  return hash === '' ? PATHS.welcome : { pathname: PATHS.root, hash };
}
