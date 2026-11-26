import { useEffect, useRef, useState, type FormEvent, type ReactElement } from 'react';
import { checkPasswordReset, type ResetIdentity } from '../api/passwordReset';
import { COPY } from '../auth/copy';
import { resetFailure } from '../auth/failures';
import { Alert } from '../components/Alert';
import { GenericError } from '../components/GenericError';
import { TextField } from '../components/TextField';
import { useResetRequest } from './useResetRequest';

type IdentityStepProps = {
  token: string;
  values: ResetIdentity;
  onChange: (values: ResetIdentity) => void;
  /** The password step was answered with "does not match", which brought the user back. */
  mismatched: boolean;
  onConfirmed: () => void;
  onLinkInvalid: () => void;
};

/** S4: login, name and surname in one window (REQ-022). */
export function IdentityStep(props: IdentityStepProps): ReactElement {
  const { token, values, onChange, mismatched, onConfirmed, onLinkInvalid } = props;
  const [carried, setCarried] = useState(mismatched);
  const loginRef = useRef<HTMLInputElement>(null);
  const { submit, error, busy } = useResetRequest(checkPasswordReset);
  const failure = resetFailure(error);
  const locked = busy || failure === 'rate_limited';
  const wrong = carried || failure === 'wrong_details';

  // Keyed on the error object too, so a second mismatch moves the focus again.
  useEffect(() => {
    if (carried || resetFailure(error) === 'wrong_details') loginRef.current?.focus();
  }, [carried, error]);

  function send(): void {
    setCarried(false);
    submit(
      { token, ...values },
      {
        onSuccess: onConfirmed,
        onError: (failed) => {
          if (resetFailure(failed) === 'link_invalid') onLinkInvalid();
        },
      },
    );
  }

  function onSubmit(event: FormEvent): void {
    event.preventDefault();
    send();
  }

  /** Name, value, change handler and lock of one field. */
  function bind(field: keyof ResetIdentity) {
    return {
      name: field,
      value: values[field],
      onChange: (value: string) => onChange({ ...values, [field]: value }),
      disabled: locked,
      type: 'text' as const,
    };
  }

  if (failure === 'generic' || failure === 'invalid') {
    return <GenericError title={COPY.identityHeading} onRetry={send} />;
  }

  return (
    <section className="card">
      <h1>{COPY.identityHeading}</h1>
      <p className="lead">{COPY.identityLead}</p>
      {wrong && <Alert>{COPY.wrongDetails}</Alert>}
      {failure === 'rate_limited' && <Alert>{COPY.tooManyAttempts}</Alert>}
      <form className="form" noValidate onSubmit={onSubmit}>
        <TextField {...bind('login')} ref={loginRef} label={COPY.loginLabel} autoComplete="username" verbatim />
        <TextField {...bind('name')} label={COPY.nameLabel} autoComplete="given-name" />
        <TextField {...bind('surname')} label={COPY.surnameLabel} autoComplete="family-name" />
        <button type="submit" className="btn btn--primary btn--block" disabled={locked} aria-busy={busy}>
          {busy ? COPY.checking : COPY.continue}
        </button>
      </form>
    </section>
  );
}
