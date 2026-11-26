import { useEffect, useRef, useState, type FormEvent, type ReactElement } from 'react';
import { useNavigate } from 'react-router';
import { completePasswordReset, type ResetIdentity } from '../api/passwordReset';
import { loginNoticeState } from '../app/loginNotice';
import { PATHS } from '../app/paths';
import { COPY } from '../auth/copy';
import { resetFailure } from '../auth/failures';
import { validatePassword } from '../auth/validation';
import { Alert } from '../components/Alert';
import { GenericError } from '../components/GenericError';
import { TextField } from '../components/TextField';
import { useResetRequest } from './useResetRequest';

type PasswordStepProps = {
  token: string;
  identity: ResetIdentity;
  onMismatch: () => void;
  onLinkInvalid: () => void;
};

/** S5: the new password (REQ-023). */
export function PasswordStep({ token, identity, onMismatch, onLinkInvalid }: PasswordStepProps): ReactElement {
  const [password, setPassword] = useState('');
  const [broken, setBroken] = useState(false);
  const inputRef = useRef<HTMLInputElement>(null);
  const navigate = useNavigate();
  const { submit, error, busy, reset } = useResetRequest(completePasswordReset);
  const failure = resetFailure(error);
  const locked = busy || failure === 'rate_limited';
  const sameAsCurrent = failure === 'invalid';

  // On arrival, and after every answer, the next thing to do is in this field.
  useEffect(() => inputRef.current?.focus(), [error]);

  function change(value: string): void {
    setPassword(value);
    setBroken(false);
    if (sameAsCurrent) reset();
  }

  function send(): void {
    if (!validatePassword(password).ok) {
      setBroken(true);
      reset();
      inputRef.current?.focus();
      return;
    }
    setBroken(false);
    submit(
      { token, password, ...identity },
      {
        onSuccess: () =>
          void navigate(PATHS.login, { replace: true, state: loginNoticeState('password-changed') }),
        onError: (failed) => {
          const answered = resetFailure(failed);
          if (answered === 'link_invalid') onLinkInvalid();
          if (answered === 'wrong_details') onMismatch();
        },
      },
    );
  }

  function onSubmit(event: FormEvent): void {
    event.preventDefault();
    send();
  }

  if (failure === 'generic') {
    return <GenericError title={COPY.newPasswordHeading} onRetry={send} />;
  }

  return (
    <section className="card">
      <h1>{COPY.newPasswordHeading}</h1>
      {failure === 'rate_limited' && <Alert>{COPY.tooManyAttempts}</Alert>}
      <form className="form" noValidate onSubmit={onSubmit}>
        <TextField
          ref={inputRef}
          label={COPY.newPasswordLabel}
          name="password"
          type="password"
          autoComplete="new-password"
          hint={COPY.newPasswordHint}
          error={broken ? COPY.passwordInvalid : sameAsCurrent ? COPY.samePassword : undefined}
          value={password}
          onChange={change}
          disabled={locked}
        />
        <button type="submit" className="btn btn--primary btn--block" disabled={locked} aria-busy={busy}>
          {busy ? COPY.saving : COPY.saveNewPassword}
        </button>
      </form>
    </section>
  );
}
