import { useId, type ReactElement } from 'react';
import { Link, useLocation } from 'react-router';
import { eventNewPath, eventPath } from '../app/paths';
import { Notice } from '../components/Notice';
import { FailureAlert } from '../rooms/FailureAlert';
import { EVENTS_COPY } from './copy';
import { FOOTBALL_MATCH, type EventSummary } from './api';
import { failureOf } from './failures';
import { loadFailureText } from './failureMessages';
import { formatEventTime } from './eventForm';
import { readDeletedEvent } from './eventNotice';
import { hasPassed, isFull } from './eventTiming';
import { useEventsList } from './queries';
import './events.css';
import { useNow } from './useNow';

type EventsSectionProps = { roomId: number };

/**
 * The events of the room, on the room page, directly under the room header (REQ-E040, REQ-E069,
 * REQ-E072). The whole row is the click target, and its name is the only link (decision D-E6).
 * "Create event" is the primary action of the section.
 */
export function EventsSection({ roomId }: EventsSectionProps): ReactElement {
  const titleId = useId();
  const list = useEventsList(roomId);
  const now = useNow();
  const deleted = readDeletedEvent(useLocation().state);

  return (
    <section className="section" aria-labelledby={titleId}>
      <div className="event-section__head">
        <h2 className="section__title" id={titleId}>
          {EVENTS_COPY.room.heading}
        </h2>
        <Link className="btn btn--primary" to={eventNewPath(roomId)}>
          {EVENTS_COPY.room.create}
        </Link>
      </div>
      {deleted !== null && <Notice kind="success">{EVENTS_COPY.notice.deleted(deleted)}</Notice>}
      <EventsBody roomId={roomId} titleId={titleId} list={list} now={now} onRetry={() => void list.refetch()} />
    </section>
  );
}

type EventsBodyProps = {
  roomId: number;
  titleId: string;
  list: ReturnType<typeof useEventsList>;
  now: Date;
  onRetry: () => void;
};

/** The list as it is: loading, failed, empty, or the rows. A failed list never shows stale rows. */
function EventsBody({ roomId, titleId, list, now, onRetry }: EventsBodyProps): ReactElement {
  if (list.isError) {
    return (
      <FailureAlert
        title={EVENTS_COPY.room.errorTitle}
        text={loadFailureText(failureOf(list.error))}
        onRetry={onRetry}
      />
    );
  }
  if (list.data === undefined) {
    return (
      <p className="progress" role="status">
        <span className="spinner" aria-hidden="true" />
        {EVENTS_COPY.room.loading}
      </p>
    );
  }
  if (list.data.length === 0) {
    return (
      <div className="empty">
        <p>{EVENTS_COPY.room.empty}</p>
      </div>
    );
  }
  return (
    <ul className="event-rows" aria-labelledby={titleId}>
      {list.data.map((event) => (
        <EventRow key={event.id} roomId={roomId} event={event} now={now} />
      ))}
    </ul>
  );
}

type EventRowProps = { roomId: number; event: EventSummary; now: Date };

/**
 * One event: the name (the link) and, for a football match, its type as text after it (REQ-T041,
 * DT-4); then the time, the seats, and Full or Past as text, never colour alone (REQ-E040). The type
 * text is outside the link; the link's stretched box still covers the whole row.
 */
function EventRow({ roomId, event, now }: EventRowProps): ReactElement {
  const full = isFull(event);
  const passed = hasPassed(event.startsAt, now);
  return (
    <li className="event-row">
      <div className="event-row__title">
        <Link className="event-row__name" to={eventPath(roomId, event.id)}>
          {event.name}
        </Link>
        {event.type === FOOTBALL_MATCH && <span className="event-type">{EVENTS_COPY.type.footballMatch}</span>}
      </div>
      <div className="event-row__meta">
        <span>{formatEventTime(event.startsAt)}</span>
        <span>{EVENTS_COPY.room.seats(event.participantCount, event.maximumUsers)}</span>
        {(full || passed) && (
          <span className="event-row__status">
            {full && <span className="badge">{EVENTS_COPY.room.full}</span>}
            {passed && <span className="badge">{EVENTS_COPY.room.past}</span>}
          </span>
        )}
      </div>
    </li>
  );
}
