import { useId, type ReactElement, type Ref } from 'react';

type FormFieldProps = {
  label: string;
  name: string;
  type: 'text' | 'number' | 'datetime-local';
  value: string;
  onChange: (value: string) => void;
  hint?: string;
  /** The message of the field's error, shown under the field and linked to it (never colour alone). */
  error?: string;
  disabled: boolean;
  autoComplete?: 'off';
  inputMode?: 'numeric';
  min?: number;
  max?: number;
  /** The spinner step of a number input; 1 unless given (the team size steps by 2). */
  step?: number;
  ref?: Ref<HTMLInputElement>;
};

/**
 * A labelled input with its hint and error linked through aria-describedby (the field of the
 * rooms TextField, for the event input types: text, whole numbers and a date and time).
 */
export function FormField(props: FormFieldProps): ReactElement {
  const { label, name, type, value, onChange, hint, error, disabled, autoComplete, inputMode, min, max, step, ref } = props;
  const id = useId();
  const hintId = `${id}-hint`;
  const errorId = `${id}-error`;
  const describedBy = [hint && hintId, error && errorId].filter(Boolean).join(' ');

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
      <input
        ref={ref}
        className="input"
        id={id}
        name={name}
        type={type}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        autoComplete={autoComplete}
        inputMode={inputMode}
        min={min}
        max={max}
        step={type === 'number' ? (step ?? 1) : undefined}
        disabled={disabled}
        aria-describedby={describedBy || undefined}
        aria-invalid={error ? true : undefined}
      />
      {error && (
        <span className="field__error" id={errorId}>
          {error}
        </span>
      )}
    </div>
  );
}
