import { useId, useRef, useState, type FormEvent, type ReactElement, type RefObject } from 'react';
import { Alert } from '../components/Alert';
import { Dialog } from '../components/Dialog';
import { TextField } from '../components/TextField';
import { ROOMS_COPY } from './copy';
import { failureOfChange, changeFailureText } from './failures';
import { checkRoomName, type RoomNameError } from './roomName';
import { useRenameRoom } from './useRenameRoom';

type RenameRoomDialogProps = {
  roomId: number;
  currentName: string;
  onCancel: () => void;
  onRenamed: () => void;
  returnFocusRef: RefObject<HTMLElement | null>;
};

function nameMessage(error: RoomNameError, count: number): string {
  if (error === 'empty') return ROOMS_COPY.form.errorEmpty;
  if (error === 'too_long') return ROOMS_COPY.form.errorTooLong(count);
  return ROOMS_COPY.form.errorChars;
}

/**
 * RM-05 (REQ-R029, REQ-R020 to REQ-R023, REQ-R075). The same name checks as the create form run
 * before submit; the server checks again and refuses a name with 400 on the field.
 */
export function RenameRoomDialog(props: RenameRoomDialogProps): ReactElement {
  const { roomId, currentName, onCancel, onRenamed, returnFocusRef } = props;
  const rename = useRenameRoom(roomId);
  const [name, setName] = useState(currentName);
  const [clientError, setClientError] = useState<string | undefined>(undefined);
  const nameRef = useRef<HTMLInputElement>(null);
  const formId = useId();
  const busy = rename.isPending || rename.isSuccess;
  const failure = failureOfChange(rename);
  const refusedName = failure === 'validation';
  const nameError = clientError ?? (refusedName ? ROOMS_COPY.form.errorServer : undefined);

  function change(value: string): void {
    setName(value);
    setClientError(undefined);
    if (rename.isError) rename.reset();
  }

  function onSubmit(event: FormEvent): void {
    event.preventDefault();
    const checked = checkRoomName(name);
    if (!checked.ok) {
      setClientError(nameMessage(checked.error, checked.count));
      nameRef.current?.focus();
      return;
    }
    rename.mutate(checked.name, { onSuccess: onRenamed });
  }

  return (
    <Dialog
      title={ROOMS_COPY.rename.title}
      busy={busy}
      failed={failure !== null}
      onDismiss={onCancel}
      returnFocusRef={returnFocusRef}
      actions={
        <>
          <button type="button" className="btn btn--secondary" disabled={busy} onClick={onCancel}>
            {ROOMS_COPY.form.cancel}
          </button>
          <button type="submit" form={formId} className="btn btn--primary" disabled={busy}>
            {busy ? ROOMS_COPY.rename.submitting : ROOMS_COPY.rename.submit}
          </button>
        </>
      }
    >
      <form id={formId} className="form" noValidate onSubmit={onSubmit}>
        {failure !== null && !refusedName && <Alert>{changeFailureText(failure)}</Alert>}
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
      </form>
    </Dialog>
  );
}
