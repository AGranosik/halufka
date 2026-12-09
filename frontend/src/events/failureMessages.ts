import { ROOMS_COPY } from '../rooms/copy';
import { EVENTS_COPY } from './copy';
import type { TeamSizeError } from './eventForm';
import type { EventFailure } from './failures';

/**
 * The texts of what went wrong, for each place that shows it. The refusals with their own text keep
 * it; the network, origin and server texts are the rooms ones (REUSED); every other change says that
 * nothing changed (REQ-E074, rooms REQ-R056). A 404 is not a text: the screen reads the event again.
 */

/** A change (edit, leave, remove, delete) that failed: the text for its dialog or page. */
function changeText(failure: EventFailure): string {
  if (failure === 'not_creator') return EVENTS_COPY.error.notCreator;
  if (failure === 'creator_cannot_leave') return EVENTS_COPY.error.creatorCannotLeave;
  if (failure === 'cannot_remove_creator') return EVENTS_COPY.error.cannotRemoveCreator;
  if (failure === 'network') return ROOMS_COPY.common.network;
  if (failure === 'origin') return ROOMS_COPY.common.origin;
  return EVENTS_COPY.error.change;
}

/** A join that failed: a full or passed event says why (REQ-E018, REQ-E020). */
export function joinFailureText(failure: EventFailure): string {
  if (failure === 'event_full') return EVENTS_COPY.reason.full;
  if (failure === 'event_passed') return EVENTS_COPY.reason.joinPassed;
  return changeText(failure);
}

/** A leave that failed after the time (REQ-E024). */
export function leaveFailureText(failure: EventFailure): string {
  return failure === 'event_passed' ? EVENTS_COPY.reason.leavePassed : changeText(failure);
}

/** A removal that failed after the time (REQ-E026). */
export function removeFailureText(failure: EventFailure): string {
  return failure === 'event_passed' ? EVENTS_COPY.reason.removePassed : changeText(failure);
}

/** An edit or a delete that failed, other than the field refusals that the edit dialog shows on the field. */
export function changeFailureText(failure: EventFailure): string {
  return changeText(failure);
}

/** An event create that failed: the form keeps its values and says so (REQ-E073, REQ-E075). */
export function createFailureText(failure: EventFailure): string {
  if (failure === 'network') return ROOMS_COPY.common.network;
  if (failure === 'origin') return ROOMS_COPY.common.origin;
  if (failure === 'server') return ROOMS_COPY.common.server;
  return EVENTS_COPY.form.failed;
}

/** A read that failed (the room or the event): the text of the alert with a Try again. */
export function loadFailureText(failure: EventFailure): string {
  if (failure === 'network') return ROOMS_COPY.common.network;
  if (failure === 'origin') return ROOMS_COPY.common.origin;
  return ROOMS_COPY.common.server;
}

/**
 * A draw that failed (event-types handoff 10.1): the alert of the draw dialog, or null when there is
 * none. A 404 closes the dialog and the page is read again (F-E7); a 401 is the session guard's.
 * `teamSizeChanged` tells a 400 whose re-read shows another team size (U4) from any other 400. Every
 * failure without a text of its own, a 5xx included, says that the teams were not drawn.
 */
export function drawFailureText(failure: EventFailure, teamSizeChanged: boolean): string | null {
  switch (failure) {
    case 'not_found':
    case 'session':
      return null;
    case 'selected_not_participant':
      return EVENTS_COPY.error.selectedNotParticipant;
    case 'validation':
      return teamSizeChanged ? EVENTS_COPY.error.teamSizeChanged : EVENTS_COPY.error.drawFailed;
    case 'not_creator':
      return EVENTS_COPY.error.notCreator;
    case 'not_football_match':
      return EVENTS_COPY.error.notFootballMatch;
    case 'network':
      return ROOMS_COPY.common.network;
    case 'origin':
      return ROOMS_COPY.common.origin;
    case 'result_declared':
      return EVENTS_COPY.error.resultDeclaredDraw;
    default:
      return EVENTS_COPY.error.drawFailed;
  }
}

/**
 * A declaration, change or clear of a result that failed (match-results handoff 10.2, EV10): the
 * alert of the "Declare winner" dialog, or null when there is none. A 404 closes the dialog and the
 * page is read again (F-E7); a 401 is the session guard's. Every failure without a text of its own
 * (400, 409 not_football_match, a 5xx, any other answer) says that the result was not saved (N1).
 */
export function resultFailureText(failure: EventFailure): string | null {
  switch (failure) {
    case 'not_found':
    case 'session':
      return null;
    case 'not_creator':
      return EVENTS_COPY.error.notCreator;
    case 'event_not_finished':
      return EVENTS_COPY.error.eventNotFinished;
    case 'no_draw':
      return EVENTS_COPY.error.noDraw;
    case 'draw_not_latest':
      return EVENTS_COPY.error.drawNotLatest;
    case 'network':
      return ROOMS_COPY.common.network;
    case 'origin':
      return ROOMS_COPY.common.origin;
    default:
      return EVENTS_COPY.error.resultFailed;
  }
}

/** The team size check that failed before submit, shown on the Team size field (REQ-T040, REQ-T046, U5). */
export function teamSizeErrorText(error: TeamSizeError): string {
  if (error === 'missing') return EVENTS_COPY.error.teamSizeEmpty;
  if (error === 'invalid') return EVENTS_COPY.error.teamSizeRange;
  return EVENTS_COPY.error.teamSizeAboveMaximum;
}
