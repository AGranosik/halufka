import type { ReactElement } from 'react';
import { Link, NavLink } from 'react-router';
import type { SessionUser } from '../api/auth';
import { PATHS } from '../app/paths';
import { COPY } from '../auth/copy';
import { ROOMS_COPY } from '../rooms/copy';

type AppHeaderProps = {
  /** Null on a public screen, which shows the brand only. */
  user: SessionUser | null;
  loggingOut: boolean;
  onLogOut: () => void;
};

/** The brand and, with a session, "Admin" (for the admin only, REQ-063) and "Log out". */
export function AppHeader({ user, loggingOut, onLogOut }: AppHeaderProps): ReactElement {
  return (
    <header className="app-header">
      <Link className="brand" to={user ? PATHS.welcome : PATHS.login}>
        {COPY.brand}
      </Link>
      {user && (
        <nav className="app-header__nav" aria-label={COPY.mainNav}>
          {/* Every signed-in user has rooms (REQ-R044, REQ-R054); NavLink marks the current section. */}
          <NavLink className={({ isActive }) => (isActive ? 'link link--current' : 'link')} to={PATHS.rooms}>
            {ROOMS_COPY.header}
          </NavLink>
          {user.isAdmin && (
            // Current on every admin screen; NavLink adds aria-current="page".
            <NavLink className={({ isActive }) => (isActive ? 'link link--current' : 'link')} to={PATHS.admin}>
              {COPY.admin}
            </NavLink>
          )}
          <button
            type="button"
            className="btn btn--secondary"
            disabled={loggingOut}
            aria-busy={loggingOut}
            onClick={onLogOut}
          >
            {COPY.logOut}
          </button>
        </nav>
      )}
    </header>
  );
}
