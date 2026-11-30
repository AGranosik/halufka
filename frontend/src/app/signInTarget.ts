import type { To } from 'react-router';
import { PATHS } from './paths';

/**
 * Where a successful login or registration goes. A visitor who came from an invitation link goes
 * back to the join page with the same fragment (REQ-R008). Anyone else goes to the welcome page,
 * as before (REQ-R008: the landing page is unchanged).
 */
export function signInTarget(hash: string): To {
  return hash === '' ? PATHS.welcome : { pathname: PATHS.root, hash };
}
