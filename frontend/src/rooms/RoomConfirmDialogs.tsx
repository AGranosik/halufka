import type { ReactElement, RefObject } from 'react';
import { ConfirmDialog } from './ConfirmDialog';
import { ROOMS_COPY } from './copy';
import { changeFailureText, failureOf, failureOfChange } from './failures';
import type { RoomInvitation, RoomMember } from './api';
import { useCreateInvitation } from './useCreateInvitation';
import { useDeleteRoom } from './useDeleteRoom';
import { useLeaveRoom } from './useLeaveRoom';
import { useRemoveMember } from './useRemoveMember';
import { useRevokeInvitation } from './useRevokeInvitation';

/**
 * The confirmations of RM-07 (REQ-R060). Each one owns the change it asks about, so its failure
 * stays in its own dialog. Cancel and Escape close the dialog without any change.
 */

type DialogCommon = {
  onCancel: () => void;
  returnFocusRef: RefObject<HTMLElement | null>;
};

/** C1: a member leaves the room. Success opens the rooms list (REQ-R059). */
export function LeaveRoomDialog({ roomId, roomName, onCancel, returnFocusRef }: DialogCommon & {
  roomId: number;
  roomName: string;
}): ReactElement {
  const leave = useLeaveRoom(roomId);
  const failure = failureOfChange(leave);
  return (
    <ConfirmDialog
      title={ROOMS_COPY.confirm.leave.title(roomName)}
      body={ROOMS_COPY.confirm.leave.body}
      submit={ROOMS_COPY.confirm.leave.submit}
      tone="danger"
      busy={leave.isPending || leave.isSuccess}
      failure={failure === null ? null : changeFailureText(failure)}
      onCancel={onCancel}
      onConfirm={() => leave.mutate()}
      returnFocusRef={returnFocusRef}
    />
  );
}

/** C2: the creator removes a member. A 404 means the person is no longer a member (REQ-R072). */
export function RemoveMemberDialog({ roomId, member, onCancel, onRemoved, onGone, returnFocusRef }: DialogCommon & {
  roomId: number;
  member: RoomMember;
  onRemoved: () => void;
  onGone: () => void;
}): ReactElement {
  const remove = useRemoveMember(roomId);
  const name = `${member.name} ${member.surname}`;
  const failure = failureOfChange(remove);
  return (
    <ConfirmDialog
      title={ROOMS_COPY.confirm.remove.title(name)}
      body={ROOMS_COPY.confirm.remove.body(name)}
      submit={ROOMS_COPY.confirm.remove.submit}
      tone="danger"
      busy={remove.isPending || remove.isSuccess}
      failure={failure === null ? null : changeFailureText(failure)}
      onCancel={onCancel}
      onConfirm={() =>
        remove.mutate(member.userId, {
          onSuccess: onRemoved,
          onError: (error) => {
            if (failureOf(error) === 'not_found') onGone();
          },
        })
      }
      returnFocusRef={returnFocusRef}
    />
  );
}

/** C3: the creator deletes the room. Success opens the rooms list (REQ-R059). */
export function DeleteRoomDialog({ roomId, roomName, onCancel, returnFocusRef }: DialogCommon & {
  roomId: number;
  roomName: string;
}): ReactElement {
  const remove = useDeleteRoom(roomId);
  const failure = failureOfChange(remove);
  return (
    <ConfirmDialog
      title={ROOMS_COPY.confirm.delete.title(roomName)}
      body={ROOMS_COPY.confirm.delete.body}
      submit={ROOMS_COPY.confirm.delete.submit}
      tone="danger"
      busy={remove.isPending || remove.isSuccess}
      failure={failure === null ? null : changeFailureText(failure)}
      onCancel={onCancel}
      onConfirm={() => remove.mutate()}
      returnFocusRef={returnFocusRef}
    />
  );
}

/** C4: the creator turns off the active link (the spec's "revoke", REQ-R013). */
export function TurnOffLinkDialog({ roomId, onCancel, onTurnedOff, returnFocusRef }: DialogCommon & {
  roomId: number;
  onTurnedOff: () => void;
}): ReactElement {
  const revoke = useRevokeInvitation(roomId);
  const failure = failureOfChange(revoke);
  return (
    <ConfirmDialog
      title={ROOMS_COPY.confirm.turnOff.title}
      body={ROOMS_COPY.confirm.turnOff.body}
      submit={ROOMS_COPY.confirm.turnOff.submit}
      tone="danger"
      busy={revoke.isPending || revoke.isSuccess}
      failure={failure === null ? null : changeFailureText(failure)}
      onCancel={onCancel}
      onConfirm={() => revoke.mutate(undefined, { onSuccess: onTurnedOff })}
      returnFocusRef={returnFocusRef}
    />
  );
}

/** C5: the creator creates a new link while one is active. The old link stops (REQ-R015, REQ-R060). */
export function NewLinkDialog({ roomId, onCancel, onCreated, returnFocusRef }: DialogCommon & {
  roomId: number;
  onCreated: (link: RoomInvitation) => void;
}): ReactElement {
  const create = useCreateInvitation(roomId);
  const failure = failureOfChange(create);
  return (
    <ConfirmDialog
      title={ROOMS_COPY.confirm.newLink.title}
      body={ROOMS_COPY.confirm.newLink.body}
      submit={ROOMS_COPY.confirm.newLink.submit}
      tone="primary"
      busy={create.isPending || create.isSuccess}
      failure={failure === null ? null : changeFailureText(failure)}
      onCancel={onCancel}
      onConfirm={() => create.mutate(undefined, { onSuccess: onCreated })}
      returnFocusRef={returnFocusRef}
    />
  );
}
