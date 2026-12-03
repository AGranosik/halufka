import { useId, useRef, useState, type MouseEvent, type ReactElement } from 'react';
import { FailureAlert } from './FailureAlert';
import type { InvitationStatus, RoomInvitation } from './api';
import { ROOMS_COPY } from './copy';
import { changeFailureText, failureOfChange } from './failures';
import { formatExpiry } from './format';
import { InvitationLinkDialog } from './InvitationLinkDialog';
import { NewLinkDialog, TurnOffLinkDialog } from './RoomConfirmDialogs';
import type { RoomNotice } from './roomNotice';
import { useCreateInvitation } from './useCreateInvitation';

type InvitationSectionProps = {
  roomId: number;
  invitation: InvitationStatus;
  onNotice: (notice: RoomNotice | null) => void;
};

type OpenDialog = 'newLink' | 'turnOff' | null;

/**
 * The creator's invitation section (RM-03; REQ-R013, REQ-R014, REQ-R055). The page shows the
 * status and the expiry, never the link: the link is shown once, in the dialog that opens after
 * it is created. Turn off link is the revoke (REQ-R013).
 */
export function InvitationSection({ roomId, invitation, onNotice }: InvitationSectionProps): ReactElement {
  const titleId = useId();
  const [dialog, setDialog] = useState<OpenDialog>(null);
  const [link, setLink] = useState<RoomInvitation | null>(null);
  const opener = useRef<HTMLElement | null>(null);
  // The first action takes the focus back after the link dialog, whichever of the two it is.
  const firstAction = useRef<HTMLButtonElement | null>(null);
  const create = useCreateInvitation(roomId);
  const failure = failureOfChange(create);

  const status =
    invitation.active && invitation.expiresAt !== null
      ? ROOMS_COPY.room.active(formatExpiry(invitation.expiresAt))
      : ROOMS_COPY.room.noLink;

  function createLink(): void {
    create.mutate(undefined, { onSuccess: (created) => setLink(created) });
  }

  function startCreate(): void {
    onNotice(null);
    createLink();
  }

  function openDialog(kind: Exclude<OpenDialog, null>, event: MouseEvent<HTMLButtonElement>): void {
    opener.current = event.currentTarget;
    onNotice(null);
    setDialog(kind);
  }

  return (
    <section className="section" aria-labelledby={titleId}>
      <h2 className="section__title" id={titleId}>
        {ROOMS_COPY.room.invite}
      </h2>
      <div className="panel">
        <p className="panel__status">{status}</p>
        {!invitation.active && failure !== null && (
          <FailureAlert text={changeFailureText(failure)} onRetry={createLink} />
        )}
        <div className="actions">
          {invitation.active ? (
            <>
              <button
                type="button"
                ref={firstAction}
                className="btn btn--secondary"
                onClick={(event) => openDialog('newLink', event)}
              >
                {ROOMS_COPY.room.createNewLink}
              </button>
              <button type="button" className="btn btn--secondary" onClick={(event) => openDialog('turnOff', event)}>
                {ROOMS_COPY.room.turnOffLink}
              </button>
            </>
          ) : (
            <button
              type="button"
              ref={firstAction}
              className="btn btn--secondary"
              disabled={create.isPending}
              onClick={startCreate}
            >
              {ROOMS_COPY.room.createLink}
            </button>
          )}
        </div>
      </div>
      {dialog === 'newLink' && (
        <NewLinkDialog
          roomId={roomId}
          returnFocusRef={opener}
          onCancel={() => setDialog(null)}
          onCreated={(created) => {
            setDialog(null);
            setLink(created);
          }}
        />
      )}
      {dialog === 'turnOff' && (
        <TurnOffLinkDialog
          roomId={roomId}
          returnFocusRef={opener}
          onCancel={() => setDialog(null)}
          onTurnedOff={() => {
            setDialog(null);
            onNotice({ kind: 'success', text: ROOMS_COPY.room.notice.linkTurnedOff });
          }}
        />
      )}
      {link !== null && (
        <InvitationLinkDialog link={link} returnFocusRef={firstAction} onClose={() => setLink(null)} />
      )}
    </section>
  );
}
