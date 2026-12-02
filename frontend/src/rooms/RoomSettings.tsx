import { useId, useRef, useState, type MouseEvent, type ReactElement } from 'react';
import { ROOMS_COPY } from './copy';
import { RenameRoomDialog } from './RenameRoomDialog';
import { DeleteRoomDialog } from './RoomConfirmDialogs';
import type { RoomNotice } from './roomNotice';

type RoomSettingsProps = {
  roomId: number;
  roomName: string;
  onNotice: (notice: RoomNotice | null) => void;
};

type OpenDialog = 'rename' | 'delete' | null;

/**
 * The creator's room settings: rename (RM-05) and delete (C3). Only the creator sees them
 * (REQ-R029, REQ-R030).
 */
export function RoomSettings({ roomId, roomName, onNotice }: RoomSettingsProps): ReactElement {
  const titleId = useId();
  const [dialog, setDialog] = useState<OpenDialog>(null);
  const opener = useRef<HTMLElement | null>(null);

  function openDialog(kind: Exclude<OpenDialog, null>, event: MouseEvent<HTMLButtonElement>): void {
    opener.current = event.currentTarget;
    onNotice(null);
    setDialog(kind);
  }

  return (
    <section className="section" aria-labelledby={titleId}>
      <h2 className="section__title" id={titleId}>
        {ROOMS_COPY.room.settings}
      </h2>
      <div className="actions">
        <button type="button" className="btn btn--secondary" onClick={(event) => openDialog('rename', event)}>
          {ROOMS_COPY.room.actions.rename}
        </button>
        <button type="button" className="btn btn--danger" onClick={(event) => openDialog('delete', event)}>
          {ROOMS_COPY.room.actions.delete}
        </button>
      </div>
      {dialog === 'rename' && (
        <RenameRoomDialog
          roomId={roomId}
          currentName={roomName}
          returnFocusRef={opener}
          onCancel={() => setDialog(null)}
          onRenamed={() => {
            setDialog(null);
            onNotice({ kind: 'success', text: ROOMS_COPY.room.notice.renamed });
          }}
        />
      )}
      {dialog === 'delete' && (
        <DeleteRoomDialog roomId={roomId} roomName={roomName} returnFocusRef={opener} onCancel={() => setDialog(null)} />
      )}
    </section>
  );
}
