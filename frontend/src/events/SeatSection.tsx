import { useId, type MouseEvent, type ReactElement } from 'react';
import { FailureAlert } from '../rooms/FailureAlert';
import { EVENTS_COPY } from './copy';

type SeatSectionProps = {
  /** A participant sees Leave event; anyone else sees Join event (REQ-E068, rule A). */
  isParticipant: boolean;
  passed: boolean;
  full: boolean;
  /** A removed viewer (EV3 viewerRemoved, REQ-E021): Join stays enabled on a full or past event. */
  viewerRemoved: boolean;
  joinPending: boolean;
  /** The alert above Join: the removed-participant text, or a join that failed. */
  joinAlert: { title?: string; text: string } | null;
  leavePending: boolean;
  onJoin: () => void;
  onLeave: (trigger: HTMLButtonElement) => void;
};

/**
 * "Your seat": the one action of the viewer on the event. A control refused by the event state is
 * shown disabled with its reason as text (rule B, REQ-E068, decision D-E5): aria-disabled, so it
 * keeps the focus, and the press does nothing.
 */
export function SeatSection(props: SeatSectionProps): ReactElement {
  const titleId = useId();
  return (
    <section className="section" aria-labelledby={titleId}>
      <h2 className="section__title" id={titleId}>
        {EVENTS_COPY.seat.heading}
      </h2>
      {props.isParticipant ? <LeaveControl {...props} /> : <JoinControl {...props} />}
    </section>
  );
}

/**
 * Join event (primary). Full (REQ-E018) or passed (REQ-E020) is refused; the passed reason comes first.
 * A removed viewer is not refused on either: the press goes to the server, which answers 404 (REQ-E021).
 */
function JoinControl({ passed, full, viewerRemoved, joinPending, joinAlert, onJoin }: SeatSectionProps): ReactElement {
  const reasonId = useId();
  const reason = viewerRemoved
    ? null
    : passed
      ? EVENTS_COPY.reason.joinPassed
      : full
        ? EVENTS_COPY.reason.full
        : null;

  function press(): void {
    if (reason === null) onJoin();
  }

  return (
    <>
      {joinAlert !== null && <FailureAlert title={joinAlert.title} text={joinAlert.text} />}
      <div className={reason === null ? 'actions' : 'control-group'}>
        <button
          type="button"
          className="btn btn--primary"
          disabled={joinPending}
          aria-busy={joinPending}
          aria-disabled={reason === null ? undefined : true}
          aria-describedby={reason === null ? undefined : reasonId}
          onClick={press}
        >
          {joinPending ? EVENTS_COPY.seat.joining : EVENTS_COPY.seat.join}
        </button>
        {reason !== null && (
          <p className="reason" id={reasonId}>
            {reason}
          </p>
        )}
      </div>
    </>
  );
}

/** Leave event (secondary). After the time it is refused (REQ-E024): shown disabled with the reason. */
function LeaveControl({ passed, leavePending, onLeave }: SeatSectionProps): ReactElement {
  const reasonId = useId();
  const reason = passed ? EVENTS_COPY.reason.leavePassed : null;

  function press(event: MouseEvent<HTMLButtonElement>): void {
    if (reason === null) onLeave(event.currentTarget);
  }

  return (
    <div className={reason === null ? 'actions' : 'control-group'}>
      <button
        type="button"
        className="btn btn--secondary"
        disabled={leavePending}
        aria-busy={leavePending}
        aria-disabled={reason === null ? undefined : true}
        aria-describedby={reason === null ? undefined : reasonId}
        onClick={press}
      >
        {leavePending ? EVENTS_COPY.seat.leaving : EVENTS_COPY.seat.leave}
      </button>
      {reason !== null && (
        <p className="reason" id={reasonId}>
          {reason}
        </p>
      )}
    </div>
  );
}
