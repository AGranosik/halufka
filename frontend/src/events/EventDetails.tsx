import { useId, useRef, useState, type ReactElement } from 'react';
import { Link, useLocation } from 'react-router';
import { roomPath } from '../app/paths';
import { Alert } from '../components/Alert';
import { Notice } from '../components/Notice';
import { Screen } from '../components/Screen';
import { useSessionUser } from '../session/useSessionUser';
import { FOOTBALL_MATCH, type EventPage, type EventParticipant } from './api';
import { EVENTS_COPY } from './copy';
import { DeclareWinnerDialog } from './DeclareWinnerDialog';
import { DrawTeamsDialog } from './DrawTeamsDialog';
import { EditEventDialog } from './EditEventDialog';
import { DeleteEventDialog, LeaveEventDialog, RemoveParticipantDialog } from './EventConfirmDialogs';
import { formatEventTime } from './eventForm';
import { readCreatedEvent } from './eventNotice';
import { hasPassed, isFull } from './eventTiming';
import { changeFailureText, joinFailureText, leaveFailureText, removeFailureText } from './failureMessages';
import { failureOf } from './failures';
import { ManageSection } from './ManageSection';
import type { ResultOutcome } from './matchResult';
import { ParticipantList } from './ParticipantList';
import { SeatSection } from './SeatSection';
import { halfOf } from './teamDraw';
import { TeamsSection } from './TeamsSection';
import { useDeleteEvent } from './useDeleteEvent';
import { useJoinEvent } from './useJoinEvent';
import { useLeaveEvent } from './useLeaveEvent';
import { useRemoveParticipant } from './useRemoveParticipant';
import { useNow } from './useNow';
import './events.css';

/**
 * The one notice of the page (REQ-E071). It shows above the content, except "Teams drawn.", "Result
 * saved." and "Result cleared.", which show at the top of the Teams section, where the focus comes
 * back after the draw or the result (REQ-T045, PSC-1; match-results REQ-M063, DM-6).
 */
type EventNotice = { kind: 'success' | 'info'; text: string; place: 'top' | 'teams' };

/** The dialog that is open, and the participant a removal is for. */
type OpenDialog =
  | { kind: 'leave' }
  | { kind: 'remove'; participant: EventParticipant }
  | { kind: 'delete' }
  | { kind: 'edit' }
  | { kind: 'draw' }
  | { kind: 'result' };

type EventDetailsProps = { roomId: number; roomName: string; event: EventPage };

function fullName(participant: EventParticipant): string {
  return `${participant.name} ${participant.surname}`;
}

/** The notice after a saved result: none when the request changed nothing (REQ-M032, REQ-M063). */
function resultNotice(outcome: ResultOutcome): EventNotice | null {
  if (outcome === 'unchanged') return null;
  const text = outcome === 'saved' ? EVENTS_COPY.notice.resultSaved : EVENTS_COPY.notice.resultCleared;
  return { kind: 'success', text, place: 'teams' };
}

/**
 * The status line of the page: the creator, the type and team size of a football match (REQ-T042),
 * the time and the seats, then Joined, Full and Past as text.
 */
function EventMeta({ event, passed }: { event: EventPage; passed: boolean }): ReactElement {
  const joined = event.isParticipant && !event.isCreator;
  const full = isFull(event);
  return (
    <p className="page-meta">
      {event.isCreator && <span className="badge badge--creator">{EVENTS_COPY.meta.creator}</span>}
      {event.type === FOOTBALL_MATCH && <span>{EVENTS_COPY.meta.footballMatch(halfOf(event.teamSize))}</span>}
      <span>{formatEventTime(event.startsAt)}</span>
      <span>{EVENTS_COPY.room.seats(event.participantCount, event.maximumUsers)}</span>
      {(joined || full || passed) && (
        <span className="event-status-line">
          {joined && <span className="badge">{EVENTS_COPY.meta.joined}</span>}
          {full && <span className="badge">{EVENTS_COPY.room.full}</span>}
          {passed && <span className="badge">{EVENTS_COPY.room.past}</span>}
        </span>
      )}
    </p>
  );
}

/**
 * The event page of a member of the room, for everyone who may see it (REQ-E067). The page owns
 * the requests of the event and shows the result: a notice after an action (REQ-E071), an alert for
 * a refusal, and the dialogs that ask first (REQ-E042).
 */
export function EventDetails({ roomId, roomName, event }: EventDetailsProps): ReactElement {
  const me = useSessionUser();
  const participantsId = useId();
  const now = useNow();
  const location = useLocation();
  const [notice, setNotice] = useState<EventNotice | null>(() =>
    readCreatedEvent(location.state) ? { kind: 'success', text: EVENTS_COPY.notice.created, place: 'top' } : null,
  );
  const [alert, setAlert] = useState<string | null>(null);
  const [dialog, setDialog] = useState<OpenDialog | null>(null);
  const opener = useRef<HTMLElement | null>(null);

  const join = useJoinEvent(roomId, event.id);
  const leave = useLeaveEvent(roomId, event.id);
  const remove = useRemoveParticipant(roomId, event.id);
  const del = useDeleteEvent(roomId, event.id);

  const passed = hasPassed(event.startsAt, now);
  const full = isFull(event);

  function openDialog(next: OpenDialog, trigger: HTMLElement): void {
    opener.current = trigger;
    setNotice(null);
    setAlert(null);
    leave.reset();
    remove.reset();
    del.reset();
    setDialog(next);
  }

  function onJoin(): void {
    join.mutate(undefined, {
      onSuccess: (joined) => {
        setNotice(joined.joined ? { kind: 'success', text: EVENTS_COPY.notice.joined(joined.name), place: 'top' } : null);
      },
    });
  }

  function onLeave(): void {
    leave.mutate(undefined, {
      onSuccess: () => {
        setDialog(null);
        setNotice({ kind: 'success', text: EVENTS_COPY.notice.left(event.name), place: 'top' });
      },
      onError: (error) => {
        if (failureOf(error) !== 'not_found') return;
        setDialog(null);
        setAlert(EVENTS_COPY.notice.notParticipant);
      },
    });
  }

  function onRemove(participant: EventParticipant): void {
    remove.mutate(participant.userId, {
      onSuccess: () => {
        setDialog(null);
        setNotice({ kind: 'success', text: EVENTS_COPY.notice.removed(fullName(participant)), place: 'top' });
      },
      onError: (error) => {
        if (failureOf(error) !== 'not_found') return;
        setDialog(null);
        setNotice({ kind: 'info', text: EVENTS_COPY.notice.memberGone, place: 'top' });
      },
    });
  }

  // A join refused with 404 is a removed participant (REQ-E021), or an event that is gone. The page
  // reads the event again after that 404: if the read loads, the removed-participant alert shows here;
  // if the read is 404 too, the page is the not-available page and this alert is not reached.
  const joinAlert =
    join.isError && failureOf(join.error) === 'not_found'
      ? { title: EVENTS_COPY.removedJoin.title, text: EVENTS_COPY.removedJoin.text }
      : join.isError
        ? { text: joinFailureText(failureOf(join.error)) }
        : null;

  const removing = remove.isPending ? (remove.variables ?? null) : null;

  return (
    <Screen>
      <section className="card card--wide">
        <Link className="back-link" to={roomPath(roomId)}>
          {EVENTS_COPY.back(roomName)}
        </Link>
        <h1>{event.name}</h1>
        <EventMeta event={event} passed={passed} />
        {notice?.place === 'top' && <Notice kind={notice.kind}>{notice.text}</Notice>}
        {alert !== null && <Alert>{alert}</Alert>}
        {event.isCreator ? (
          <ManageSection
            onEdit={(trigger) => openDialog({ kind: 'edit' }, trigger)}
            onDelete={(trigger) => openDialog({ kind: 'delete' }, trigger)}
          />
        ) : (
          <SeatSection
            isParticipant={event.isParticipant}
            passed={passed}
            full={full}
            viewerRemoved={event.viewerRemoved}
            joinPending={join.isPending}
            joinAlert={joinAlert}
            leavePending={leave.isPending}
            onJoin={onJoin}
            onLeave={(trigger) => openDialog({ kind: 'leave' }, trigger)}
          />
        )}
        <section className="section" aria-labelledby={participantsId}>
          <h2 className="section__title" id={participantsId}>
            {EVENTS_COPY.participants.heading}
          </h2>
          <ParticipantList
            participants={event.participants}
            viewerId={me.id}
            canRemove={event.isCreator}
            removalPassed={passed}
            removingId={removing}
            onRemove={(participant, trigger) => openDialog({ kind: 'remove', participant }, trigger)}
          />
        </section>
        {event.type === FOOTBALL_MATCH && (
          <TeamsSection
            event={event}
            now={now}
            viewerId={me.id}
            notice={notice?.place === 'teams' ? notice.text : null}
            onDraw={(trigger) => openDialog({ kind: 'draw' }, trigger)}
            onResult={(trigger) => openDialog({ kind: 'result' }, trigger)}
          />
        )}
      </section>
      {dialog?.kind === 'leave' && (
        <LeaveEventDialog
          eventName={event.name}
          busy={leave.isPending || leave.isSuccess}
          failure={leave.isError ? leaveFailureText(failureOf(leave.error)) : null}
          onCancel={() => setDialog(null)}
          onConfirm={onLeave}
          returnFocusRef={opener}
        />
      )}
      {dialog?.kind === 'remove' && (
        <RemoveParticipantDialog
          participant={dialog.participant}
          busy={remove.isPending || remove.isSuccess}
          failure={remove.isError ? removeFailureText(failureOf(remove.error)) : null}
          onCancel={() => setDialog(null)}
          onConfirm={() => onRemove(dialog.participant)}
          returnFocusRef={opener}
        />
      )}
      {dialog?.kind === 'delete' && (
        <DeleteEventDialog
          eventName={event.name}
          busy={del.isPending || del.isSuccess}
          failure={del.isError ? changeFailureText(failureOf(del.error)) : null}
          onCancel={() => setDialog(null)}
          onConfirm={() => del.mutate()}
          returnFocusRef={opener}
        />
      )}
      {dialog?.kind === 'edit' && (
        <EditEventDialog
          roomId={roomId}
          event={event}
          returnFocusRef={opener}
          onCancel={() => setDialog(null)}
          onSaved={() => {
            setDialog(null);
            setNotice({ kind: 'success', text: EVENTS_COPY.notice.saved, place: 'top' });
          }}
        />
      )}
      {dialog?.kind === 'draw' && event.type === FOOTBALL_MATCH && (
        <DrawTeamsDialog
          roomId={roomId}
          eventId={event.id}
          teamSize={event.teamSize}
          participants={event.participants}
          viewerId={me.id}
          returnFocusRef={opener}
          onCancel={() => setDialog(null)}
          onDrawn={() => {
            setDialog(null);
            setNotice({ kind: 'success', text: EVENTS_COPY.notice.teamsDrawn, place: 'teams' });
          }}
        />
      )}
      {dialog?.kind === 'result' && event.latestDraw !== null && (
        <DeclareWinnerDialog
          roomId={roomId}
          eventId={event.id}
          latestDraw={event.latestDraw}
          result={event.result}
          returnFocusRef={opener}
          onCancel={() => setDialog(null)}
          onSaved={(outcome) => {
            setDialog(null);
            setNotice(resultNotice(outcome));
          }}
        />
      )}
    </Screen>
  );
}
