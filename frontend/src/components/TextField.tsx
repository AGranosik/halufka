import { useId, useState, type ReactElement, type Ref } from 'react';

type TextFieldProps = {
  label: string;
  name: string;
  /** `password` adds the Show / Hide toggle. */
  type: 'text' | 'password';
  value: string;
  onChange: (value: string) => void;
  autoComplete: 'username' | 'current-password' | 'new-password' | 'given-name' | 'family-name' | 'off';
  /** For identifiers typed as they are: no capitalisation, no spell check. */
  verbatim?: boolean;
  hint?: string;
  error?: string;
  disabled: boolean;
  ref?: Ref<HTMLInputElement>;
};

/** A labelled input with its hint and error linked through aria-describedby. */
export function TextField(props: TextFieldProps): ReactElement {
  const { label, name, type, value, onChange, autoComplete, verbatim, hint, error, disabled, ref } = props;
  const [revealed, setRevealed] = useState(false);
  const id = useId();
  const hintId = `${id}-hint`;
  const errorId = `${id}-error`;
  const describedBy = [hint && hintId, error && errorId].filter(Boolean).join(' ');

  const input = (
    <input
      ref={ref}
      className="input"
      id={id}
      name={name}
      type={type === 'password' && revealed ? 'text' : type}
      value={value}
      onChange={(event) => onChange(event.target.value)}
      autoComplete={autoComplete}
      // A revealed password is typed as it is, like a login.
      autoCapitalize={verbatim || type === 'password' ? 'none' : undefined}
      spellCheck={verbatim || type === 'password' ? false : undefined}
      disabled={disabled}
      aria-describedby={describedBy || undefined}
      aria-invalid={error ? true : undefined}
    />
  );

  return (
    <div className={error ? 'field field--invalid' : 'field'}>
      <label className="field__label" htmlFor={id}>
        {label}
      </label>
      {hint && (
        <span className="field__hint" id={hintId}>
          {hint}
        </span>
      )}
      {type === 'password' ? (
        <div className="input-wrap">
          {input}
          <button
            type="button"
            className="toggle"
            aria-label={`${revealed ? 'Hide' : 'Show'} ${label.toLowerCase()}`}
            onClick={() => setRevealed((shown) => !shown)}
          >
            {revealed ? 'Hide' : 'Show'}
          </button>
        </div>
      ) : (
        input
      )}
      {error && (
        <span className="field__error" id={errorId}>
          {error}
        </span>
      )}
    </div>
  );
}
