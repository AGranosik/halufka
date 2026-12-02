import type { ReactElement } from 'react';
import { Navigate, useLocation } from 'react-router';
import { invitationLink } from '../app/invitationLink';
import { PATHS, roomPath } from '../app/paths';
import { Screen } from '../components/Screen';
import { ROOMS_COPY } from './copy';
import { failureText, type Failure } from './failures';
import { FailureAlert } from './FailureAlert';
import { joinedState } from './joinedNotice';
import { LinkNotValid } from './LinkNotValid';
import { ResultCard } from './ResultCard';
import { useInvitationJoin } from './useInvitationJoin';

const GO_TO_ROOMS = { label: ROOMS_COPY.common.goToRooms, to: PATHS.rooms };

function JoinProgress({ text }: { text: string }): ReactElement {
  return (
    <Screen>
      <section className="card">
        <h1>{text}</h1>
        <span className="spinner" aria-hidden="true" />
      </section>
    </Screen>
  );
}

/** The refusals of the join (REQ-R025, REQ-R026, REQ-R034), and the failures that a retry can help. */
function JoinFailure({ failure, onRetry }: { failure: Failure; onRetry: () => void }): ReactElement {
  if (failure === 'invalid' || failure === 'validation') return <LinkNotValid />;
  if (failure === 'room_full') {
    return <ResultCard title={ROOMS_COPY.join.full.title} body={ROOMS_COPY.join.full.body} action={GO_TO_ROOMS} />;
  }
  if (failure === 'room_limit') {
    return <ResultCard title={ROOMS_COPY.join.limit.title} body={ROOMS_COPY.join.limit.body} action={GO_TO_ROOMS} />;
  }
  if (failure === 'rate_limited') {
    return <ResultCard title={ROOMS_COPY.join.rate.title} body={ROOMS_COPY.join.rate.body} action={GO_TO_ROOMS} />;
  }
  return (
    <Screen>
      <section className="card">
        <FailureAlert text={failureText(failure)} onRetry={onRetry} />
      </section>
    </Screen>
  );
}

function JoinFlow({ token }: { token: string }): ReactElement {
  const state = useInvitationJoin(token);
  if (state.kind === 'joined') {
    // REQ-R018: the room page. The joined notice is only for a new member (REQ-R016).
    return <Navigate to={roomPath(state.roomId)} replace state={state.joined ? joinedState(state.roomName) : null} />;
  }
  if (state.kind === 'failed') return <JoinFailure failure={state.failure} onRetry={state.retry} />;
  return <JoinProgress text={state.kind === 'checking' ? ROOMS_COPY.join.checking : ROOMS_COPY.join.joining} />;
}

/**
 * The join page at "/" (REQ-R002, REQ-R007, REQ-R050). The token is the fragment. With no token
 * after the "#", the "link not valid" page is shown and nothing is sent (REQ-R032).
 */
export function JoinPage(): ReactElement {
  const token = invitationLink(useLocation()).hash.slice(1);
  if (token === '') return <LinkNotValid />;
  return <JoinFlow token={token} />;
}
