import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useId, useRef, type ReactElement, type ReactNode } from 'react';
import { refreshRoom } from '../rooms/queries';
import { FailureAlert } from '../rooms/FailureAlert';
import type { PointsRow } from './api';
import { EVENTS_COPY } from './copy';
import { loadFailureText } from './failureMessages';
import { failureOf } from './failures';
import { refreshPoints, usePoints } from './queries';
import { winRatioOf } from './winRatio';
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
 * DM-10): every active member with their points, appearances and win ratio (points-stats REQ-PS030),
 * in the server's order (most points first, then name, surname and user ID, REQ-M052, REQ-PS032). Only
 * this section waits or fails; the rest of the page stays usable (UM4). A 404 reads the room again, so
 * the room page shows its own not-available page (handoff 10.2).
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
 * empty state: the list always holds the viewer (REQ-M051). The heading row comes only with the rows,
 * never while the list loads or after it failed (points-stats REQ-PS033). */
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
    <div className="points-stats">
      <PointsHead />
      <ol className="points-rows" aria-labelledby={titleId}>
        {points.data.map((row) => (
          <PointsRowItem key={row.userId} row={row} isViewer={row.userId === viewerId} />
        ))}
      </ol>
    </div>
  );
}

/**
 * The heading row over the numbers (points-stats REQ-PS033, DS-2): an empty cell over the names, then
 * the three column names. Plain text, no sorting. It is hidden from screen readers, because each number
 * cell carries its column name (US-2 (a), REQ-PS035).
 */
function PointsHead(): ReactElement {
  const { columns } = EVENTS_COPY.points;
  return (
    <div className="points-head" aria-hidden="true">
      <span />
      <span className="points-head__label">{columns.points}</span>
      <span className="points-head__label">{columns.appearances}</span>
      <span className="points-head__label">{columns.winRatio}</span>
    </div>
  );
}

/**
 * One row: the name and surname, "You" on the viewer's row, the login below (DM-10), then three bare
 * numbers under the heading row: the points (bold), the appearances and the win ratio, "{p}%" or a
 * dash with no appearances (points-stats REQ-PS022, REQ-PS023, REQ-PS033, DS-3). The spaces keep the
 * row readable as one text: "Anna Kovacs anna.k Points 5 Appearances 7 Win ratio 71%".
 */
function PointsRowItem({ row, isViewer }: { row: PointsRow; isViewer: boolean }): ReactElement {
  const { columns } = EVENTS_COPY.points;
  const ratio = winRatioOf(row.points, row.appearances);
  return (
    <li className="points-row points-row--stats">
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
      <ValueCell column={columns.points} className="points-row__value">
        {row.points}
      </ValueCell>{' '}
      <ValueCell column={columns.appearances} className="points-row__value points-row__value--plain">
        {row.appearances}
      </ValueCell>{' '}
      {ratio.kind === 'percent' ? (
        <ValueCell column={columns.winRatio} className="points-row__value points-row__value--plain">
          {EVENTS_COPY.points.percent(ratio.percent)}
        </ValueCell>
      ) : (
        <ValueCell column={columns.winRatio} className="points-row__value points-row__value--plain points-row__value--none">
          <span aria-hidden="true">{EVENTS_COPY.points.noRatio}</span>
          <span className="visually-hidden">{EVENTS_COPY.points.noAppearances}</span>
        </ValueCell>
      )}
    </li>
  );
}

type ValueCellProps = {
  /** The column name, read before the value: "Points 5" (points-stats REQ-PS035, US-2 (a)). */
  column: string;
  className: string;
  children: ReactNode;
};

/**
 * A number cell of a row: its column name for screen readers only, then the value. The space inside
 * the hidden name separates it from the value in the row's text.
 */
function ValueCell({ column, className, children }: ValueCellProps): ReactElement {
  return (
    <span className={className}>
      <span className="visually-hidden">
        {column}
        {' '}
      </span>
      {children}
    </span>
  );
}
