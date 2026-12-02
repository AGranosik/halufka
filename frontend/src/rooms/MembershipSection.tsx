import { useId, useRef, useState, type ReactElement } from 'react';
import { ROOMS_COPY } from './copy';
import { LeaveRoomDialog } from './RoomConfirmDialogs';

type MembershipSectionProps = {
  roomId: number;
  roomName: string;
};

/**
 * The member's own membership: Leave room (REQ-R027). The creator has no such action (REQ-R073).
 * Leave is a secondary action, in its own section away from the member list.
 */
export function MembershipSection({ roomId, roomName }: MembershipSectionProps): ReactElement {
  const titleId = useId();
  const [leaving, setLeaving] = useState(false);
  const opener = useRef<HTMLButtonElement | null>(null);

  return (
    <section className="section" aria-labelledby={titleId}>
      <h2 className="section__title" id={titleId}>
        {ROOMS_COPY.room.membership}
      </h2>
      <div className="actions">
        <button type="button" ref={opener} className="btn btn--secondary" onClick={() => setLeaving(true)}>
          {ROOMS_COPY.room.actions.leave}
        </button>
      </div>
      {leaving && (
        <LeaveRoomDialog
          roomId={roomId}
          roomName={roomName}
          returnFocusRef={opener}
          onCancel={() => setLeaving(false)}
        />
      )}
    </section>
  );
}
