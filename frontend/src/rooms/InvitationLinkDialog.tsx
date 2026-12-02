import { useId, useRef, useState, type ReactElement, type RefObject } from 'react';
import { Dialog } from '../components/Dialog';
import type { RoomInvitation } from './api';
import { ROOMS_COPY } from './copy';
import { formatExpiry } from './format';

/** A browser offers a clipboard on a secure address only; a plain HTTP address on a LAN has none. */
function browserHasClipboard(): boolean {
  return navigator.clipboard !== undefined;
}

type InvitationLinkDialogProps = {
  link: RoomInvitation;
  onClose: () => void;
  /** Takes the focus back when the dialog closes. */
  returnFocusRef: RefObject<HTMLElement | null>;
};

/**
 * RM-06 (REQ-R055): the link, shown once, right after it is created. The link is in a read-only
 * text box beside Copy link, so it can always be selected. Without a clipboard, Copy link selects
 * the text and the note says so. Only Close and Escape close it; a click outside does nothing.
 */
export function InvitationLinkDialog({ link, onClose, returnFocusRef }: InvitationLinkDialogProps): ReactElement {
  const [clipboard, setClipboard] = useState(browserHasClipboard);
  const [copied, setCopied] = useState(false);
  const boxRef = useRef<HTMLTextAreaElement>(null);
  const boxId = useId();
  const noteId = useId();

  function selectLink(): void {
    boxRef.current?.focus();
    boxRef.current?.select();
  }

  async function copy(): Promise<void> {
    if (clipboard) {
      try {
        await navigator.clipboard.writeText(link.url);
        setCopied(true);
        return;
      } catch {
        // The browser refused the copy: the text is selected instead, and the note is shown.
        setClipboard(false);
      }
    }
    selectLink();
  }

  return (
    <Dialog
      title={ROOMS_COPY.linkDialog.title}
      busy={false}
      failed={false}
      onDismiss={onClose}
      returnFocusRef={returnFocusRef}
      actions={
        <button type="button" className="btn btn--secondary" onClick={onClose}>
          {ROOMS_COPY.linkDialog.close}
        </button>
      }
    >
      <p>{ROOMS_COPY.linkDialog.body(formatExpiry(link.expiresAt))}</p>
      <div className="notice">
        <span className="notice__icon" aria-hidden="true">
          !
        </span>
        <p>{ROOMS_COPY.linkDialog.warning}</p>
      </div>
      <div className="copy-row">
        <div className="field">
          <label className="field__label" htmlFor={boxId}>
            {ROOMS_COPY.linkDialog.textbox}
          </label>
          <textarea
            id={boxId}
            ref={boxRef}
            className="input input--link"
            rows={2}
            readOnly
            value={link.url}
            aria-describedby={clipboard ? undefined : noteId}
          />
          {!clipboard && (
            <span className="field__hint" id={noteId}>
              {ROOMS_COPY.linkDialog.note}
            </span>
          )}
        </div>
        <button type="button" className="btn btn--primary btn--block" onClick={() => void copy()}>
          {ROOMS_COPY.linkDialog.copy}
        </button>
      </div>
      {copied && (
        <p className="status-text" role="status">
          {ROOMS_COPY.linkDialog.copied}
        </p>
      )}
    </Dialog>
  );
}
