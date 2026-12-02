import type { ReactElement, RefObject } from 'react';
import { Alert } from '../components/Alert';
import { Dialog } from '../components/Dialog';
import { ROOMS_COPY } from './copy';

type ConfirmDialogProps = {
  title: string;
  body: string;
  submit: string;
  /** Destructive choices are danger (C1 to C4); creating a new link is primary (C5). */
  tone: 'danger' | 'primary';
  busy: boolean;
  /** The text of a change that did not happen. The dialog stays open with nothing changed (REQ-R056). */
  failure: string | null;
  onCancel: () => void;
  onConfirm: () => void;
  /** Takes the focus back when the dialog closes. */
  returnFocusRef: RefObject<HTMLElement | null>;
};

/** RM-07: a yes-or-no question before a change. Cancel is the safe choice and has the focus. */
export function ConfirmDialog(props: ConfirmDialogProps): ReactElement {
  const { title, body, submit, tone, busy, failure, onCancel, onConfirm, returnFocusRef } = props;
  return (
    <Dialog
      title={title}
      busy={busy}
      failed={failure !== null}
      onDismiss={onCancel}
      returnFocusRef={returnFocusRef}
      actions={
        <>
          <button type="button" className="btn btn--secondary" disabled={busy} onClick={onCancel}>
            {ROOMS_COPY.form.cancel}
          </button>
          <button
            type="button"
            className={tone === 'danger' ? 'btn btn--danger' : 'btn btn--primary'}
            disabled={busy}
            onClick={onConfirm}
          >
            {busy ? ROOMS_COPY.common.working : submit}
          </button>
        </>
      }
    >
      {failure !== null && <Alert>{failure}</Alert>}
      <p>{body}</p>
    </Dialog>
  );
}
