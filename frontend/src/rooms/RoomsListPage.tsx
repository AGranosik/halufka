import type { ReactElement } from 'react';
import { Link } from 'react-router';
import { PATHS, roomPath } from '../app/paths';
import { Screen } from '../components/Screen';
import type { RoomSummary } from './api';
import { ROOMS_COPY } from './copy';
import { failureOf, failureText } from './failures';
import { FailureAlert } from './FailureAlert';
import { useRoomsList } from './queries';

const SKELETON_ROWS = ['first', 'second', 'third'] as const;

/** One ruled row. The whole row is the link to the room page (D-9); the role is text with a symbol. */
function RoomRow({ room }: { room: RoomSummary }): ReactElement {
  const creator = room.role === 'creator';
  return (
    <li className="room-row">
      <Link className="room-row__name" to={roomPath(room.id)}>
        {room.name}
      </Link>
      <p className="room-row__meta">
        <span className="room-role">
          <span className="room-role__symbol" aria-hidden="true">
            {creator ? '●' : '○'}
          </span>
          {creator ? ROOMS_COPY.roles.creator : ROOMS_COPY.roles.member}
        </span>
        <span>{ROOMS_COPY.list.members(room.memberCount)}</span>
      </p>
    </li>
  );
}

function LoadingRows(): ReactElement {
  return (
    <>
      <p className="progress" role="status">
        <span className="spinner" aria-hidden="true" />
        {ROOMS_COPY.list.loading}
      </p>
      <ul className="room-rows" aria-hidden="true">
        {SKELETON_ROWS.map((key) => (
          <li key={key} className="room-row room-row--skeleton">
            <span className="skeleton skeleton--title" />
          </li>
        ))}
      </ul>
    </>
  );
}

/** RM-01 (REQ-R009, REQ-R061, REQ-R062). The rows are in the order the API sends them. */
export function RoomsListPage(): ReactElement {
  const { data, isError, error, refetch } = useRoomsList();

  function content(): ReactElement {
    if (isError) {
      return (
        <FailureAlert
          title={ROOMS_COPY.list.errorTitle}
          text={failureText(failureOf(error))}
          onRetry={() => void refetch()}
        />
      );
    }
    if (data === undefined) return <LoadingRows />;
    if (data.length === 0) {
      return (
        <div className="empty">
          <p>
            {ROOMS_COPY.list.empty}{' '}
            <Link className="link" to={PATHS.roomNew}>
              {ROOMS_COPY.list.emptyLink}
            </Link>
          </p>
        </div>
      );
    }
    return (
      <ul className="room-rows" aria-label={ROOMS_COPY.list.title}>
        {data.map((room) => (
          <RoomRow key={room.id} room={room} />
        ))}
      </ul>
    );
  }

  return (
    <Screen>
      <div className="rooms-page">
        <div className="page-head">
          <h1>{ROOMS_COPY.list.title}</h1>
          <Link className="btn btn--primary" to={PATHS.roomNew}>
            {ROOMS_COPY.list.create}
          </Link>
        </div>
        {content()}
      </div>
    </Screen>
  );
}
