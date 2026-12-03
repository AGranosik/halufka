import { ROOMS_COPY } from '../rooms/copy';
import { EVENTS_COPY } from './copy';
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
