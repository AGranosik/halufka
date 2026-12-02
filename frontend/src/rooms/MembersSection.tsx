import { useRef, useState, type MouseEvent, type ReactElement } from 'react';
import type { RoomMember } from './api';
import { ROOMS_COPY } from './copy';
import { RemoveMemberDialog } from './RoomConfirmDialogs';
import type { RoomNotice } from './roomNotice';

type MembersSectionProps = {
  roomId: number;
  members: RoomMember[];
  ownId: number;
  /** The creator sees Remove on every row except the creator's own row (REQ-R031, REQ-R072). */
  creator: boolean;
  onNotice: (notice: RoomNotice | null) => void;
};

function fullName(member: RoomMember): string {
  return `${member.name} ${member.surname}`;
}

/**
 * The member list (REQ-R010). The order is the order the API sends (creator first, then join
 * time, REQ-R010): a removal only takes the row out, it does not sort the list again.
 */
export function MembersSection({ roomId, members, ownId, creator, onNotice }: MembersSectionProps): ReactElement {
  const [removing, setRemoving] = useState<RoomMember | null>(null);
  const opener = useRef<HTMLElement | null>(null);

  function openRemoval(member: RoomMember, event: MouseEvent<HTMLButtonElement>): void {
    opener.current = event.currentTarget;
    onNotice(null);
    setRemoving(member);
  }

  return (
    <section className="section">
      <h2 className="section__title">{ROOMS_COPY.room.members}</h2>
      <ul className="list" aria-label={ROOMS_COPY.room.members}>
        {members.map((member) => (
          <li key={member.userId} className="member-item">
            <div className="member-item__who">
              <span className="member-item__name">{fullName(member)}</span>
              <span className="member-item__login">{member.login}</span>
            </div>
            <div className="member-item__side">
              <div className="member-item__badges">
                {member.role === 'creator' && <span className="badge badge--creator">{ROOMS_COPY.roles.creator}</span>}
                {member.userId === ownId && <span className="badge badge--you">{ROOMS_COPY.room.you}</span>}
              </div>
              {creator && member.role !== 'creator' && (
                <button type="button" className="btn btn--secondary" onClick={(event) => openRemoval(member, event)}>
                  {ROOMS_COPY.room.remove}{' '}
                  <span className="visually-hidden">{fullName(member)}</span>
                </button>
              )}
            </div>
          </li>
        ))}
      </ul>
      {removing !== null && (
        <RemoveMemberDialog
          roomId={roomId}
          member={removing}
          returnFocusRef={opener}
          onCancel={() => setRemoving(null)}
          onRemoved={() => {
            setRemoving(null);
            onNotice({ kind: 'success', text: ROOMS_COPY.room.notice.memberRemoved(fullName(removing)) });
          }}
          onGone={() => {
            setRemoving(null);
            onNotice({ kind: 'info', text: ROOMS_COPY.room.notice.memberGone });
          }}
        />
      )}
    </section>
  );
}
