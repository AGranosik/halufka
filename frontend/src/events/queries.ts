import { useQuery, type QueryClient } from '@tanstack/react-query';
import { unwrap } from '../api/client';
import { ON_LOAD_ONLY } from '../rooms/queries';
import { getEvent, getPoints, listEvents } from './api';

export const eventsListKey = (roomId: number) => ['events', 'list', roomId] as const;
export const eventKey = (roomId: number, eventId: number) => ['events', 'event', roomId, eventId] as const;
export const pointsKey = (roomId: number) => ['events', 'points', roomId] as const;

/** EV2: the events of a room, read when the room page opens (rooms ON_LOAD_ONLY). */
export function useEventsList(roomId: number) {
  return useQuery({
    queryKey: eventsListKey(roomId),
    queryFn: async () => unwrap(await listEvents(roomId)),
    ...ON_LOAD_ONLY,
  });
}

/** EV3: the event page, read when it opens (rooms ON_LOAD_ONLY). */
export function useEvent(roomId: number, eventId: number) {
  return useQuery({
    queryKey: eventKey(roomId, eventId),
    queryFn: async () => unwrap(await getEvent(roomId, eventId)),
    ...ON_LOAD_ONLY,
  });
}

/** Reads the event page again, so it shows what the server now says (for example the latest draw). */
export function refreshEvent(client: QueryClient, roomId: number, eventId: number): Promise<void> {
  return client.invalidateQueries({ queryKey: eventKey(roomId, eventId) });
}

/** Marks the room's event list as out of date; it is read again the next time it is shown. */
export function refreshEventsList(client: QueryClient, roomId: number): Promise<void> {
  return client.invalidateQueries({ queryKey: eventsListKey(roomId) });
}

/**
 * Reads the event page and the room's event list again after a change, or after a 404 (the event
 * or the caller's place in it is gone), so the screen shows what the server now says.
 */
export async function refreshEventAndList(client: QueryClient, roomId: number, eventId: number): Promise<void> {
  await Promise.all([
    client.invalidateQueries({ queryKey: eventKey(roomId, eventId) }),
    client.invalidateQueries({ queryKey: eventsListKey(roomId) }),
  ]);
}

/**
 * PT1: the points of every active member of the room (REQ-M051, REQ-M052), read when the room page
 * opens (rooms ON_LOAD_ONLY). Points are computed by the server when read (REQ-M044).
 */
export function usePoints(roomId: number) {
  return useQuery({
    queryKey: pointsKey(roomId),
    queryFn: async () => unwrap(await getPoints(roomId)),
    ...ON_LOAD_ONLY,
  });
}

/**
 * Reads the room's points again while they are shown, and marks them out of date otherwise, after a
 * request that can change them (a declaration, a change or a clear of a result, REQ-M044).
 */
export function refreshPoints(client: QueryClient, roomId: number): Promise<void> {
  return client.invalidateQueries({ queryKey: pointsKey(roomId) });
}
