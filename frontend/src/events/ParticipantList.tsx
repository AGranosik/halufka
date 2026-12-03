import { useId, type MouseEvent, type ReactElement } from 'react';
import type { EventParticipant } from './api';
import { EVENTS_COPY } from './copy';

type ParticipantListProps = {
  /** In the order the API sends them: the creator first, then join order, then user ID (REQ-E067). */
  participants: EventParticipant[];
  viewerId: number;
  /** The creator sees Remove on every row except the creator's own row (REQ-E068, OQ-E53). */
  canRemove: boolean;
  /** After the time, each Remove is refused: it is disabled and the reason is shown once above the list (REQ-E026). */
  removalPassed: boolean;
  /** The participant whose removal is sent, if any: that row reads Removing... (REQ-E073). */
  removingId: number | null;
  onRemove: (participant: EventParticipant, trigger: HTMLButtonElement) => void;
};

function fullName(participant: EventParticipant): string {
  return `${participant.name} ${participant.surname}`;
}

/**
 * The participant list of the event page. The list is not sorted here: the order is the server's,
 * because the join time is not in the answer. Labels: Creator on the creator row, You on the viewer row.
 */
export function ParticipantList(props: ParticipantListProps): ReactElement {
  const { participants, viewerId, canRemove, removalPassed, removingId, onRemove } = props;
  const reasonId = useId();
  const refused = canRemove && removalPassed;

  return (
    <>
      {refused && (
        <p className="reason" id={reasonId}>
          {EVENTS_COPY.reason.removePassed}
        </p>
      )}
      <ul className="list" aria-label={EVENTS_COPY.participants.heading}>
        {participants.map((participant) => {
          const removing = removingId === participant.userId;
          return (
            <li key={participant.userId} className="member-item">
              <div className="member-item__who">
                <span className="member-item__name">{fullName(participant)}</span>
                <span className="member-item__login">{participant.login}</span>
              </div>
              <div className="member-item__side">
                <div className="member-item__badges">
                  {participant.isCreator && (
                    <span className="badge badge--creator">{EVENTS_COPY.participants.creator}</span>
                  )}
                  {participant.userId === viewerId && (
                    <span className="badge badge--you">{EVENTS_COPY.participants.you}</span>
                  )}
                </div>
                {canRemove && !participant.isCreator && (
                  <RemoveButton
                    participant={participant}
                    busy={removing}
                    refused={refused}
                    reasonId={reasonId}
                    onRemove={onRemove}
                  />
                )}
              </div>
            </li>
          );
        })}
      </ul>
    </>
  );
}

type RemoveButtonProps = {
  participant: EventParticipant;
  busy: boolean;
  refused: boolean;
  reasonId: string;
  onRemove: (participant: EventParticipant, trigger: HTMLButtonElement) => void;
};

/** Remove for one row. Refused after the time: aria-disabled, so it keeps focus and its reason is read with it. */
function RemoveButton({ participant, busy, refused, reasonId, onRemove }: RemoveButtonProps): ReactElement {
  const label = busy ? EVENTS_COPY.participants.removing : EVENTS_COPY.participants.remove;
  function press(event: MouseEvent<HTMLButtonElement>): void {
    if (refused || busy) return;
    onRemove(participant, event.currentTarget);
  }
  return (
    <button
      type="button"
      className="btn btn--secondary"
      disabled={busy}
      aria-busy={busy}
      aria-disabled={refused ? true : undefined}
      aria-describedby={refused ? reasonId : undefined}
      onClick={press}
    >
      {label} <span className="visually-hidden">{fullName(participant)}</span>
    </button>
  );
}
