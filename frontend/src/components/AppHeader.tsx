import type { ReactElement } from 'react';
import { Link, NavLink } from 'react-router';
import type { SessionUser } from '../api/auth';
import { PATHS } from '../app/paths';
import { COPY } from '../auth/copy';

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
