import { useEffect, useId, useRef, type KeyboardEvent, type MouseEvent, type ReactElement, type RefObject } from 'react';
import { createPortal } from 'react-dom';
import { COPY } from '../auth/copy';
import { Alert } from '../components/Alert';

type DeleteDialogProps = {
  fullName: string;
  busy: boolean;
  failed: boolean;
  onCancel: () => void;
  onConfirm: () => void;
  /** Takes the focus back when the dialog closes. */
  returnFocusRef: RefObject<HTMLElement | null>;
};

/** Where Tab goes next, wrapping around; `from` is -1 when the focus is on no button. */
function nextIndex(from: number, step: 1 | -1, count: number): number {
  if (from < 0) return step === 1 ? 0 : count - 1;
  return (from + step + count) % count;
}

/**
 * Puts everything beside `layer` in the body (the app, header included) out of reach.
 * Returns the way back, which leaves alone what was inert already.
 */
function makeRestInert(layer: Element | null): () => void {
  const rest = [...document.body.children].filter((element) => element !== layer && !element.hasAttribute('inert'));
  rest.forEach((element) => element.setAttribute('inert', ''));
  return () => rest.forEach((element) => element.removeAttribute('inert'));
}

/**
 * S11: the confirmation before a delete (REQ-020). A modal dialog: the focus moves in, stays
 * in, and returns to the trigger; Escape cancels. Header and page behind it are inert.
 */
export function DeleteDialog(props: DeleteDialogProps): ReactElement {
  const { fullName, busy, failed, onCancel, onConfirm, returnFocusRef } = props;
  const scrimRef = useRef<HTMLDivElement>(null);
  const dialogRef = useRef<HTMLDivElement>(null);
  const cancelRef = useRef<HTMLButtonElement>(null);
  const titleId = useId();
  const textId = useId();

  useEffect(() => {
    const trigger = returnFocusRef.current;
    const restore = makeRestInert(scrimRef.current);
    return () => {
      // In this order: an inert element cannot take the focus.
      restore();
      trigger?.focus();
    };
  }, [returnFocusRef]);

  // The safe choice has the focus, on opening and after a failure. While busy both buttons are
  // disabled: keep the focus on the dialog. (A fast failure may never render as busy.)
  useEffect(() => {
    (busy ? dialogRef : cancelRef).current?.focus();
  }, [busy, failed]);

  function onKeyDown(event: KeyboardEvent<HTMLDivElement>): void {
    if (event.key === 'Escape' && !busy) onCancel();
    if (event.key !== 'Tab') return;
    event.preventDefault();
    const buttons = [...event.currentTarget.querySelectorAll<HTMLButtonElement>('button:not([disabled])')];
    const from = buttons.findIndex((button) => button === document.activeElement);
    buttons[nextIndex(from, event.shiftKey ? -1 : 1, buttons.length)]?.focus();
  }

  /** A click beside the dialog must not drop the focus out of it. */
  function onScrimMouseDown(event: MouseEvent): void {
    if (event.target === event.currentTarget) event.preventDefault();
  }

  return createPortal(
    <div ref={scrimRef} className="scrim scrim--modal" onMouseDown={onScrimMouseDown}>
      <div
        ref={dialogRef}
        className="dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        aria-describedby={textId}
        aria-busy={busy}
        tabIndex={-1}
        onKeyDown={onKeyDown}
      >
        <h2 id={titleId}>{COPY.deleteHeading}</h2>
        <div id={textId}>{failed ? <Alert>{COPY.deleteError}</Alert> : <p>{COPY.deleteBody(fullName)}</p>}</div>
        <div className="btn-row">
          <button ref={cancelRef} type="button" className="btn btn--secondary" disabled={busy} onClick={onCancel}>
            {COPY.cancel}
          </button>
          <button type="button" className="btn btn--danger" disabled={busy} onClick={onConfirm}>
            {busy ? COPY.deleting : COPY.deleteUser}
          </button>
        </div>
      </div>
    </div>,
    document.body,
  );
}
