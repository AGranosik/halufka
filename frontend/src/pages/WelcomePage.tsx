import type { ReactElement } from 'react';
import { COPY } from '../auth/copy';
import { Screen } from '../components/Screen';
import { useSessionUser } from '../session/useSessionUser';

export function WelcomePage(): ReactElement {
  const { name, surname } = useSessionUser();
  return (
    <Screen>
      <section className="card">
        <h1>{COPY.welcome(name, surname)}</h1>
        <p className="lead">{COPY.loggedIn}</p>
      </section>
    </Screen>
  );
}
