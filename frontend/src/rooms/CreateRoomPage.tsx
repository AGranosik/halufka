import { useRef, useState, type FormEvent, type ReactElement } from 'react';
import { Link } from 'react-router';
import { PATHS } from '../app/paths';
import { Screen } from '../components/Screen';
import { TextField } from '../components/TextField';
import { ROOMS_COPY } from './copy';
import { failureText } from './failures';
import { FailureAlert } from './FailureAlert';
import { useCreateRoom } from './useCreateRoom';
import { checkRoomName, type RoomNameError } from './roomName';

function nameMessage(error: RoomNameError, count: number): string {
  if (error === 'empty') return ROOMS_COPY.form.errorEmpty;
  if (error === 'too_long') return ROOMS_COPY.form.errorTooLong(count);
  return ROOMS_COPY.form.errorChars;
}

/** RM-02 (REQ-R001, REQ-R020 to REQ-R023, REQ-R075). The name is checked before submit, and again by the server. */
export function CreateRoomPage(): ReactElement {
  const { create, busy, failure, reset } = useCreateRoom();
  const [name, setName] = useState('');
  const [clientError, setClientError] = useState<string | undefined>(undefined);
  const nameRef = useRef<HTMLInputElement>(null);

  function change(value: string): void {
    setName(value);
    setClientError(undefined);
    if (failure !== null) reset();
  }

  function send(): void {
    const checked = checkRoomName(name);
    if (!checked.ok) {
      setClientError(nameMessage(checked.error, checked.count));
      nameRef.current?.focus();
      return;
    }
    create(checked.name);
  }

  function onSubmit(event: FormEvent): void {
    event.preventDefault();
    send();
  }

  const nameError = clientError ?? (failure === 'validation' ? ROOMS_COPY.form.errorServer : undefined);
  // A session that ended is left to the session guard, which goes to the login page (REQ-R033).
  const otherFailure =
    failure === null || failure === 'validation' || failure === 'room_limit' || failure === 'session'
      ? null
      : failure;

  return (
    <Screen>
      <section className="card">
        <h1>{ROOMS_COPY.form.title}</h1>
        {failure === 'room_limit' && (
          <FailureAlert title={ROOMS_COPY.common.limit} text={ROOMS_COPY.form.limitHint} />
        )}
        {otherFailure !== null && (
          <FailureAlert title={ROOMS_COPY.form.notCreated} text={failureText(otherFailure)} onRetry={send} />
        )}
        <form className="form" noValidate onSubmit={onSubmit}>
          <TextField
            ref={nameRef}
            label={ROOMS_COPY.form.name}
            name="name"
            type="text"
            autoComplete="off"
            value={name}
            onChange={change}
            hint={ROOMS_COPY.form.hint}
            error={nameError}
            disabled={busy}
          />
          <button type="submit" className="btn btn--primary btn--block" disabled={busy} aria-busy={busy}>
            {busy ? ROOMS_COPY.form.submitting : ROOMS_COPY.form.submit}
          </button>
        </form>
        <div className="btn-row">
          <Link className="btn btn--secondary" to={PATHS.rooms}>
            {ROOMS_COPY.form.cancel}
          </Link>
        </div>
      </section>
    </Screen>
  );
}
