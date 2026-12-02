import { useEffect, useRef, useState, type FormEvent, type ReactElement } from 'react';
import { Link, useLocation } from 'react-router';
import { register } from '../api/auth';
import { invitationLink, keptLinkTo } from '../app/invitationLink';
import { PATHS } from '../app/paths';
import { signInTarget } from '../app/signInTarget';
import { COPY } from '../auth/copy';
import { registerFailure } from '../auth/failures';
import { checkRegistration, REGISTER_FIELDS, type RegisterErrors, type RegisterValues } from '../auth/registerForm';
import { useSignIn } from '../auth/useSignIn';
import type { ValidationField } from '../auth/validation';
import { Alert } from '../components/Alert';
import { GenericError } from '../components/GenericError';
import { Screen } from '../components/Screen';
import { TextField } from '../components/TextField';

const EMPTY: RegisterValues = { login: '', password: '', name: '', surname: '' };

function focusField(form: HTMLFormElement | null, field: ValidationField): void {
  const input = form?.elements.namedItem(field);
  if (input instanceof HTMLInputElement) input.focus();
}

export function RegisterPage(): ReactElement {
  const link = invitationLink(useLocation());
  const [values, setValues] = useState(EMPTY);
  const [errors, setErrors] = useState<RegisterErrors>({});
  const formRef = useRef<HTMLFormElement>(null);
  const { submit, error, busy, reset } = useSignIn(register, signInTarget(link.hash, link.bare));
  const failure = registerFailure(error);
  const locked = busy || failure === 'rate_limited';

  // A duplicate is reported once the answer is in and the field is enabled again.
  // Keyed on the error object, so a second duplicate answer moves the focus again.
  useEffect(() => {
    const answered = registerFailure(error);
    if (answered === 'login_taken') focusField(formRef.current, 'login');
    if (answered === 'name_taken') focusField(formRef.current, 'name');
  }, [error]);

  function change(field: ValidationField, value: string): void {
    setValues((current) => ({ ...current, [field]: value }));
    setErrors((current) => ({ ...current, [field]: undefined }));
    // A duplicate answer no longer applies once the duplicated value is edited.
    const editsLogin = failure === 'login_taken' && field === 'login';
    const editsPair = failure === 'name_taken' && (field === 'name' || field === 'surname');
    if (editsLogin || editsPair) reset();
  }

  function send(): void {
    const checked = checkRegistration(values);
    if (checked.ok) {
      setErrors({});
      submit(checked.input);
      return;
    }
    setErrors(checked.errors);
    const first = REGISTER_FIELDS.find((field) => checked.errors[field] !== undefined);
    if (first) focusField(formRef.current, first);
  }

  function onSubmit(event: FormEvent): void {
    event.preventDefault();
    send();
  }

  /** Name, value, change handler and lock of one field. */
  function bind(field: ValidationField) {
    return {
      name: field,
      value: values[field],
      onChange: (value: string) => change(field, value),
      disabled: locked,
    };
  }

  if (failure === 'generic' || failure === 'invalid') {
    return (
      <Screen>
        {/* The same values cannot pass after a 400, so "Try again" goes back to the form. */}
        <GenericError title={COPY.createAnAccount} onRetry={failure === 'invalid' ? reset : send} />
      </Screen>
    );
  }

  return (
    <Screen>
      <section className="card">
        <h1>{COPY.createAnAccount}</h1>
        {failure === 'rate_limited' && <Alert>{COPY.tooManyAttempts}</Alert>}
        <form ref={formRef} className="form" noValidate onSubmit={onSubmit}>
          <TextField
            {...bind('login')}
            label={COPY.loginLabel}
            type="text"
            autoComplete="username"
            verbatim
            hint={COPY.loginHint}
            error={errors.login ?? (failure === 'login_taken' ? COPY.loginTaken : undefined)}
          />
          <TextField
            {...bind('password')}
            label={COPY.passwordLabel}
            type="password"
            autoComplete="new-password"
            hint={COPY.passwordHint}
            error={errors.password}
          />
          <TextField
            {...bind('name')}
            label={COPY.nameLabel}
            type="text"
            autoComplete="given-name"
            hint={COPY.personNameHint}
            error={errors.name ?? (failure === 'name_taken' ? COPY.nameTaken : undefined)}
          />
          <TextField
            {...bind('surname')}
            label={COPY.surnameLabel}
            type="text"
            autoComplete="family-name"
            hint={COPY.personNameHint}
            error={errors.surname}
          />
          <button type="submit" className="btn btn--primary btn--block" disabled={locked} aria-busy={busy}>
            {busy ? COPY.creatingAccount : COPY.createAccount}
          </button>
        </form>
        <p className="card__foot">
          {COPY.haveAccount}{' '}
          <Link className="link" to={keptLinkTo(PATHS.login, link)}>
            {COPY.logIn}
          </Link>
        </p>
      </section>
    </Screen>
  );
}
