import { isRecord } from '../api/guards';

/**
 * What an event screen is told by the way it was opened. The create and the delete hooks navigate
 * on success; the state they pass is read here, so the next page can say what happened (REQ-E071).
 */

/** The history state of a page opened by a create. */
export function createdEventState(): { createdEvent: true } {
  return { createdEvent: true };
}

/** True when the history state says that an event was just created. History state is untrusted. */
export function readCreatedEvent(state: unknown): boolean {
  return isRecord(state) && state.createdEvent === true;
}

/** The history state of the room page opened by a delete. */
export function deletedEventState(name: string): { deletedEvent: string } {
  return { deletedEvent: name };
}

/** The name of the event that was just deleted, or null when the state says nothing of it. */
export function readDeletedEvent(state: unknown): string | null {
  if (!isRecord(state)) return null;
  return typeof state.deletedEvent === 'string' ? state.deletedEvent : null;
}
