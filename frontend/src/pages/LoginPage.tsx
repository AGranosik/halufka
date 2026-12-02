import { useEffect, useRef, useState, type FormEvent, type ReactElement } from 'react';
import { Link, useLocation } from 'react-router';
import { login } from '../api/auth';
import { invitationLink, keptLinkTo } from '../app/invitationLink';
import { readLoginNotice } from '../app/loginNotice';
import { PATHS } from '../app/paths';
import { signInTarget } from '../app/signInTarget';
import { COPY } from '../auth/copy';
import { loginFailure } from '../auth/failures';
import { useSignIn } from '../auth/useSignIn';
import { Alert } from '../components/Alert';
import { GenericError } from '../components/GenericError';
import { Notice } from '../components/Notice';
import { Screen } from '../components/Screen';
import { TextField } from '../components/TextField';
import { ROOMS_COPY } from '../rooms/copy';

export function LoginPage(): ReactElement {
  const location = useLocation();
  const link = invitationLink(location);
  const state: unknown = location.state;
  const [notice, setNotice] = useState(() => readLoginNotice(state));
  const [loginName, setLoginName] = useState('');
  const [password, setPassword] = useState('');
  const passwordRef = useRef<HTMLInputElement>(null);
  const { submit, error, busy } = useSignIn(login, signInTarget(link.hash, link.bare));
  const failure = loginFailure(error);
  const locked = busy || failure === 'rate_limited';

  // After a 401 the next thing to do is retype the password (the field is enabled again now).
  // Keyed on the error object, so a second 401 moves the focus again.
  useEffect(() => {
    if (loginFailure(error) === 'wrong_details') passwordRef.current?.focus();
  }, [error]);

  function send(): void {
    setNotice(null);
    submit({ login: loginName, password }, (failed) => {
      if (loginFailure(failed) === 'wrong_details') setPassword('');
    });
  }

  function onSubmit(event: FormEvent): void {
    event.preventDefault();
    send();
  }

  if (failure === 'generic') {
    return (
      <Screen>
        <GenericError title={COPY.logIn} onRetry={send} />
      </Screen>
    );
  }

  return (
    <Screen>
      <section className="card">
        <h1>{COPY.logIn}</h1>
        {(link.hash !== '' || link.bare) && <p className="lead">{ROOMS_COPY.join.loginContext}</p>}
        {notice === 'session-ended' && <Notice kind="info">{COPY.sessionEnded}</Notice>}
        {notice === 'password-changed' && <Notice kind="success">{COPY.passwordChanged}</Notice>}
        {failure === 'wrong_details' && <Alert>{COPY.wrongDetails}</Alert>}
        {failure === 'rate_limited' && <Alert>{COPY.tooManyAttempts}</Alert>}
        <form className="form" noValidate onSubmit={onSubmit}>
          <TextField
            label={COPY.loginLabel}
            name="login"
            type="text"
            autoComplete="username"
            verbatim
            value={loginName}
            onChange={setLoginName}
            disabled={locked}
          />
          <TextField
            ref={passwordRef}
            label={COPY.passwordLabel}
            name="password"
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={setPassword}
            disabled={locked}
          />
          <button type="submit" className="btn btn--primary btn--block" disabled={locked} aria-busy={busy}>
            {busy ? COPY.loggingIn : COPY.logIn}
          </button>
        </form>
        <p className="card__foot">
          {COPY.noAccountYet}{' '}
          <Link className="link" to={keptLinkTo(PATHS.register, link)}>
            {COPY.createAnAccount}
          </Link>
        </p>
      </section>
    </Screen>
  );
}
