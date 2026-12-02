import { useQuery, type QueryClient } from '@tanstack/react-query';
import { unwrap } from '../api/client';
import { getRoom, listRooms } from './api';

export const ROOMS_LIST_KEY = ['rooms', 'list'] as const;
export const roomKey = (roomId: number) => ['rooms', 'room', roomId] as const;

/**
 * Read when the screen opens, and not again on window focus or reconnect. `gcTime: 0` drops the
 * data on leaving, so the next opening reads again (the admin screens do the same).
 */
export const ON_LOAD_ONLY = {
  staleTime: Infinity,
  gcTime: 0,
  refetchOnWindowFocus: false,
  refetchOnReconnect: false,
} as const;

/** R2: the rooms of the signed-in user, in the order the API sends them. */
export function useRoomsList() {
  return useQuery({ queryKey: ROOMS_LIST_KEY, queryFn: async () => unwrap(await listRooms()), ...ON_LOAD_ONLY });
}

/** R3: the room page. */
export function useRoom(roomId: number) {
  return useQuery({ queryKey: roomKey(roomId), queryFn: async () => unwrap(await getRoom(roomId)), ...ON_LOAD_ONLY });
}

/**
 * Reads the room page again after a change to the room, or after a 404 (the room or the membership
 * is gone, REQ-R048). The page then shows what the server now says: the room, or "not available".
 */
export function refreshRoom(client: QueryClient, roomId: number): Promise<void> {
  return client.invalidateQueries({ queryKey: roomKey(roomId) });
}

/** Marks the rooms list as out of date; it is read again the next time it is shown. */
export function refreshRoomsList(client: QueryClient): Promise<void> {
  return client.invalidateQueries({ queryKey: ROOMS_LIST_KEY });
}
