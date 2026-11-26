import type { ReactElement } from 'react';
import { Screen } from '../components/Screen';

/** Stand-in for an unknown path: the design has no screen for it. */
export function NotFoundPage(): ReactElement {
  return (
    <Screen>
      <section className="card">
        <h1>Page not found</h1>
        <p className="lead">This screen is not built yet.</p>
      </section>
    </Screen>
  );
}
