import type { ReactElement, ReactNode } from 'react';
import { COPY } from '../auth/copy';
import { useLogout } from '../session/useLogout';
import { useOptionalSessionUser } from '../session/useSessionUser';
import { AppHeader } from './AppHeader';
import { LoadError } from './LoadError';

/** Page frame of every screen: the header, then the main area. */
export function Screen({ children }: { children: ReactNode }): ReactElement {
  const user = useOptionalSessionUser();
  const logout = useLogout();

  return (
    <div className="screen">
      <AppHeader user={user} loggingOut={logout.busy} onLogOut={logout.start} />
      <main className="main">
        {/* Above the page, not instead of it: a reset link on screen must survive this. */}
        {logout.failed && (
          <section className="card">
            <LoadError message={COPY.genericError} onRetry={logout.start} />
          </section>
        )}
        {children}
      </main>
    </div>
  );
}
