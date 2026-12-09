import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useId, useRef, type ReactElement } from 'react';
import { refreshRoom } from '../rooms/queries';
import { FailureAlert } from '../rooms/FailureAlert';
import type { PointsRow } from './api';
import { EVENTS_COPY } from './copy';
import { loadFailureText } from './failureMessages';
import { failureOf } from './failures';
import { refreshPoints, usePoints } from './queries';
import './events.css';

type PointsSectionProps = {
  roomId: number;
  /** The signed-in user: their row says "You" (UM2). */
  viewerId: number;
  /**
   * The user IDs of the room's members as the room page has them, joined. When it changes after the
   * first load (the room creator removed a member), the points are read again, so the list holds
   * exactly the active members (REQ-M051, handoff 10.7).
   */
  membersKey: string;
};

/**
 * The points of the room, on the room page directly below Events (match-results REQ-M064, DM-9,
 * DM-10): every active member with their points, in the server's order (most points first, then name,
 * surname and user ID, REQ-M052). Only this section waits or fails; the rest of the page stays usable
 * (UM4). A 404 reads the room again, so the room page shows its own not-available page (handoff 10.2).
 */
export function PointsSection({ roomId, viewerId, membersKey }: PointsSectionProps): ReactElement {
  const titleId = useId();
  const client = useQueryClient();
  const points = usePoints(roomId);
  const notFound = points.isError && failureOf(points.error) === 'not_found';
  const readFor = useRef(membersKey);

  // The points query is read once when the page opens (ON_LOAD_ONLY); a change of the members on this
  // page reads it again. The first render is skipped: the query is being read already.
  useEffect(() => {
    if (readFor.current === membersKey) return;
    readFor.current = membersKey;
    void refreshPoints(client, roomId);
  }, [client, roomId, membersKey]);

  useEffect(() => {
    if (notFound) void refreshRoom(client, roomId);
  }, [client, roomId, notFound]);

  return (
    <section className="section" aria-labelledby={titleId}>
      <h2 className="section__title" id={titleId}>
        {EVENTS_COPY.points.heading}
      </h2>
      <PointsBody titleId={titleId} points={points} viewerId={viewerId} onRetry={() => void points.refetch()} />
    </section>
  );
}

type PointsBodyProps = {
  titleId: string;
  points: ReturnType<typeof usePoints>;
  viewerId: number;
  onRetry: () => void;
};

/** The list as it is: failed, loading, or the rows. A failed list never shows stale rows. There is no
 * empty state: the list always holds the viewer (REQ-M051). */
function PointsBody({ titleId, points, viewerId, onRetry }: PointsBodyProps): ReactElement {
  if (points.isError) {
    return (
      <FailureAlert
        title={EVENTS_COPY.points.errorTitle}
        text={loadFailureText(failureOf(points.error))}
        onRetry={onRetry}
      />
    );
  }
  if (points.data === undefined) {
    return (
      <p className="progress" role="status">
        <span className="spinner" aria-hidden="true" />
        {EVENTS_COPY.points.loading}
      </p>
    );
  }
  return (
    <ol className="points-rows" aria-labelledby={titleId}>
      {points.data.map((row) => (
        <PointsRowItem key={row.userId} row={row} isViewer={row.userId === viewerId} />
      ))}
    </ol>
  );
}

/**
 * One row: the name and surname, "You" on the viewer's row, the login below, and the points on the
 * right, "{n} points" or "1 point" (DM-10). The spaces keep the row readable as one text.
 */
function PointsRowItem({ row, isViewer }: { row: PointsRow; isViewer: boolean }): ReactElement {
  return (
    <li className="points-row">
      <div className="points-row__who">
        <span className="points-row__name">
          <span>{`${row.name} ${row.surname}`}</span>
          {isViewer && (
            <>
              {' '}
              <span className="badge badge--you">{EVENTS_COPY.participants.you}</span>
            </>
          )}
        </span>{' '}
        <span className="points-row__login">{row.login}</span>
      </div>{' '}
      <span className="points-row__value">{EVENTS_COPY.points.value(row.points)}</span>
    </li>
  );
}
