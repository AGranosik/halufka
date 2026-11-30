import type { ReactElement, RefObject } from 'react';
import { COPY } from '../auth/copy';
import { Alert } from '../components/Alert';
import { Dialog } from '../components/Dialog';

type DeleteDialogProps = {
  fullName: string;
  busy: boolean;
  failed: boolean;
  onCancel: () => void;
  onConfirm: () => void;
  /** Takes the focus back when the dialog closes. */
  returnFocusRef: RefObject<HTMLElement | null>;
};

/**
 * S11: the confirmation before a delete (REQ-020). The shared dialog does the focus, the inert
 * page and Escape; the safe choice (Cancel) has the focus.
 */
export function DeleteDialog(props: DeleteDialogProps): ReactElement {
  const { fullName, busy, failed, onCancel, onConfirm, returnFocusRef } = props;
  return (
    <Dialog
      title={COPY.deleteHeading}
      busy={busy}
      failed={failed}
      onDismiss={onCancel}
      returnFocusRef={returnFocusRef}
      actions={
        <>
          <button type="button" className="btn btn--secondary" disabled={busy} onClick={onCancel}>
            {COPY.cancel}
          </button>
          <button type="button" className="btn btn--danger" disabled={busy} onClick={onConfirm}>
            {busy ? COPY.deleting : COPY.deleteUser}
          </button>
        </>
      }
    >
      {failed ? <Alert>{COPY.deleteError}</Alert> : <p>{COPY.deleteBody(fullName)}</p>}
    </Dialog>
  );
}
