import { isRecord } from '../api/guards';

/** The room page is opened after a join with this navigation state, so it can say "You joined ...". */
export function joinedState(roomName: string): { joinedRoom: string } {
  return { joinedRoom: roomName };
}

/** History state is untrusted: anything but a room name reads as no join. */
export function readJoinedRoom(state: unknown): string | null {
  if (!isRecord(state)) return null;
  return typeof state.joinedRoom === 'string' ? state.joinedRoom : null;
}
