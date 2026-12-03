import type { ReactElement } from 'react';
import { useParams } from 'react-router';
import { PATHS } from '../app/paths';
import { Screen } from '../components/Screen';
import { FailureAlert } from '../rooms/FailureAlert';
import { ResultCard } from '../rooms/ResultCard';
import { useRoom } from '../rooms/queries';
import { EVENTS_COPY } from './copy';
import { EventDetails } from './EventDetails';
import { failureOf } from './failures';
import { loadFailureText } from './failureMessages';
import { parsePositiveId } from './routeIds';
import { useEvent } from './queries';

/**
 * The event page is not there for this user: deleted, a room the user is not in, or a former creator
 * (E-09). Its way out is the rooms list for every case (spec 7.3, OQ-E78 item 1).
 */
function EventUnavailable(): ReactElement {
  return (
    <ResultCard
      title={EVENTS_COPY.notAvailable.title}
      body={EVENTS_COPY.notAvailable.body}
      action={{ label: EVENTS_COPY.notAvailable.backToRooms, to: PATHS.rooms }}
    />
  );
}

/**
 * Reads the room (for its name in the back link) and the event. A 404 on either is the not-available
 * page; any other failure is an alert with Try again, and the page is not shown with stale data.
 */
function EventRoute({ roomId, eventId }: { roomId: number; eventId: number }): ReactElement {
  const room = useRoom(roomId);
  const event = useEvent(roomId, eventId);

  const notFound =
    (room.isError && failureOf(room.error) === 'not_found') || (event.isError && failureOf(event.error) === 'not_found');
  if (notFound) return <EventUnavailable />;

  if (room.isError || event.isError) {
    const error = room.isError ? room.error : event.error;
    return (
      <Screen>
        <section className="card">
          <FailureAlert
            title={EVENTS_COPY.load.errorTitle}
            text={loadFailureText(failureOf(error))}
            onRetry={() => {
              void room.refetch();
              void event.refetch();
            }}
          />
        </section>
      </Screen>
    );
  }

  if (room.data === undefined || event.data === undefined) {
    return (
      <Screen>
        <section className="card">
          <p className="progress" role="status">
            <span className="spinner" aria-hidden="true" />
            {EVENTS_COPY.load.loading}
          </p>
        </section>
      </Screen>
    );
  }

  return <EventDetails roomId={roomId} roomName={room.data.name} event={event.data} />;
}

/** EV3 page: /rooms/{id}/events/{eventId} (REQ-E067, REQ-E068). */
export function EventPage(): ReactElement {
  const params = useParams();
  const roomId = parsePositiveId(params.roomId);
  const eventId = parsePositiveId(params.eventId);
  if (roomId === null || eventId === null) return <EventUnavailable />;
  return <EventRoute roomId={roomId} eventId={eventId} />;
}
