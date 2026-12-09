import { useState, type ReactElement } from 'react';
import { Link, useLocation, useParams } from 'react-router';
import { PATHS } from '../app/paths';
import { EventsSection } from '../events/EventsSection';
import { PointsSection } from '../events/PointsSection';
import { Notice } from '../components/Notice';
import { Screen } from '../components/Screen';
import { useSessionUser } from '../session/useSessionUser';
import { ROOMS_COPY } from './copy';
import { failureOf, failureText } from './failures';
import { FailureAlert } from './FailureAlert';
import { InvitationSection } from './InvitationSection';
import { readJoinedRoom } from './joinedNotice';
import { MembersSection } from './MembersSection';
import { MembershipSection } from './MembershipSection';
import { useRoom } from './queries';
import { ResultCard } from './ResultCard';
import type { RoomNotice } from './roomNotice';
import { RoomSettings } from './RoomSettings';

/** The room id of the path, or null when it is not a positive whole number. */
function parseRoomId(value: string | undefined): number | null {
  if (value === undefined || !/^[1-9]\d*$/.test(value)) return null;
  const id = Number(value);
  return Number.isSafeInteger(id) ? id : null;
}

/** The notice after a join (REQ-R018, question 6). The join page passes the room name in the history state. */
function joinedNoticeOf(state: unknown): RoomNotice | null {
  const roomName = readJoinedRoom(state);
  return roomName === null ? null : { kind: 'success', text: ROOMS_COPY.room.joined(roomName) };
}

/** RM-10: one page for a room that does not exist, is deleted, or where the user is not a member. */
function RoomNotAvailable(): ReactElement {
  return (
    <ResultCard
      title={ROOMS_COPY.notAvailable.title}
      body={ROOMS_COPY.notAvailable.body}
      action={{ label: ROOMS_COPY.common.goToRooms, to: PATHS.rooms }}
    />
  );
}

function RoomDetails({ roomId }: { roomId: number }): ReactElement {
  const { data, isError, error, refetch } = useRoom(roomId);
  const location = useLocation();
  const me = useSessionUser();
  // One line above the content: the join notice first, then the notice of the last action.
  const [notice, setNotice] = useState<RoomNotice | null>(() => joinedNoticeOf(location.state));

  if (isError) {
    const failure = failureOf(error);
    if (failure === 'not_found') return <RoomNotAvailable />;
    return (
      <Screen>
        <section className="card card--wide">
          <FailureAlert
            title={ROOMS_COPY.room.errorTitle}
            text={failureText(failure)}
            onRetry={() => void refetch()}
          />
        </section>
      </Screen>
    );
  }

  if (data === undefined) {
    return (
      <Screen>
        <section className="card card--wide">
          <p className="progress" role="status">
            <span className="spinner" aria-hidden="true" />
            {ROOMS_COPY.room.loading}
          </p>
        </section>
      </Screen>
    );
  }

  const creator = data.role === 'creator';
  const roleLabel = creator ? ROOMS_COPY.roles.creator : ROOMS_COPY.roles.member;

  return (
    <Screen>
      <section className="card card--wide">
        <Link className="back-link" to={PATHS.rooms}>
          {ROOMS_COPY.room.back}
        </Link>
        <h1>{data.name}</h1>
        <p className="page-meta">
          <span className={creator ? 'badge badge--creator' : 'badge'}>{roleLabel}</span>
        </p>
        {notice !== null && <Notice kind={notice.kind}>{notice.text}</Notice>}
        <EventsSection roomId={roomId} />
        <PointsSection
          roomId={roomId}
          viewerId={me.id}
          membersKey={data.members.map((member) => member.userId).join(',')}
        />
        {creator && <InvitationSection roomId={roomId} invitation={data.invitation} onNotice={setNotice} />}
        <MembersSection
          roomId={roomId}
          members={data.members}
          ownId={me.id}
          creator={creator}
          onNotice={setNotice}
        />
        {creator && data.members.length === 1 && <p className="lead">{ROOMS_COPY.room.onlyYou}</p>}
        {creator ? (
          <RoomSettings roomId={roomId} roomName={data.name} onNotice={setNotice} />
        ) : (
          <MembershipSection roomId={roomId} roomName={data.name} />
        )}
      </section>
    </Screen>
  );
}

/**
 * RM-03 and RM-04 (REQ-R010, REQ-R055, REQ-R059, REQ-R062, REQ-R073). The sections, in order: Events,
 * Points (match-results DM-9, directly below Events), then Invitation link, Members and Room settings
 * for the creator, or Members and Membership for a member.
 */
export function RoomPage(): ReactElement {
  const { roomId } = useParams();
  const id = parseRoomId(roomId);
  if (id === null) return <RoomNotAvailable />;
  return <RoomDetails roomId={id} />;
}
