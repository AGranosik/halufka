import type { ReactElement, RefObject } from 'react';
import { ConfirmDialog } from '../rooms/ConfirmDialog';
import type { EventParticipant } from './api';
import { EVENTS_COPY } from './copy';

/**
 * The confirmations of leave, remove a participant and delete (REQ-E042). Each one asks first, and
 * its change is made by the event page, which owns the request and reads its state. The dialogs
 * show the state: busy while the request is sent, and the failure text when it did not happen.
 */

type ConfirmCommon = {
  busy: boolean;
  /** The text of a change that did not happen; the dialog stays open with nothing changed. */
  failure: string | null;
  onCancel: () => void;
  onConfirm: () => void;
  /** Takes the focus back to the control that opened the dialog. */
  returnFocusRef: RefObject<HTMLElement | null>;
};

/** Leave event: the safe choice is Cancel, and the confirm is primary (the design, screen 05). */
export function LeaveEventDialog({ eventName, ...common }: ConfirmCommon & { eventName: string }): ReactElement {
  return (
    <ConfirmDialog
      title={EVENTS_COPY.confirm.leave.title(eventName)}
      body={EVENTS_COPY.confirm.leave.body}
      submit={EVENTS_COPY.confirm.leave.submit}
      tone="primary"
      {...common}
    />
  );
}

/** Remove participant: the creator's change to another person; the confirm is danger. */
export function RemoveParticipantDialog({
  participant,
  ...common
}: ConfirmCommon & { participant: EventParticipant }): ReactElement {
  const name = `${participant.name} ${participant.surname}`;
  return (
    <ConfirmDialog
      title={EVENTS_COPY.confirm.remove.title}
      body={EVENTS_COPY.confirm.remove.body(name)}
      submit={EVENTS_COPY.confirm.remove.submit}
      tone="danger"
      {...common}
    />
  );
}

/** Delete event: the creator's change for everyone; the confirm is danger (REQ-E038). */
export function DeleteEventDialog({ eventName, ...common }: ConfirmCommon & { eventName: string }): ReactElement {
  return (
    <ConfirmDialog
      title={EVENTS_COPY.confirm.delete.title(eventName)}
      body={EVENTS_COPY.confirm.delete.body}
      submit={EVENTS_COPY.confirm.delete.submit}
      tone="danger"
      {...common}
    />
  );
}
