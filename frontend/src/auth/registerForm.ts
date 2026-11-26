import type { RegisterInput } from '../api/auth';
import { COPY } from './copy';
import { validateLogin, validateName, validatePassword, validateSurname, type ValidationField } from './validation';

export type RegisterValues = Record<ValidationField, string>;
export type RegisterErrors = Partial<Record<ValidationField, string>>;

/** In screen order: the first broken one gets the focus. */
export const REGISTER_FIELDS: readonly ValidationField[] = ['login', 'password', 'name', 'surname'];

type Checked = { ok: true; input: RegisterInput } | { ok: false; errors: RegisterErrors };

/** Applies the input rules before sending. `input` carries the normalised name and surname. */
export function checkRegistration(values: RegisterValues): Checked {
  const login = validateLogin(values.login);
  const password = validatePassword(values.password);
  const name = validateName(values.name);
  const surname = validateSurname(values.surname);
  if (login.ok && password.ok && name.ok && surname.ok) {
    return {
      ok: true,
      input: { login: login.value, password: password.value, name: name.value, surname: surname.value },
    };
  }
  return {
    ok: false,
    errors: {
      ...(login.ok ? {} : { login: COPY.loginInvalid }),
      ...(password.ok ? {} : { password: COPY.passwordInvalid }),
      ...(name.ok ? {} : { name: COPY.personNameInvalid }),
      ...(surname.ok ? {} : { surname: COPY.personNameInvalid }),
    },
  };
}
