import { useMutation, useQueryClient } from '@tanstack/react-query';
import { unwrap } from '../api/client';
import { joinEvent, type EventJoin } from './api';
import { failureOf } from './failures';
import { refreshEventAndList } from './queries';

/**
 * EV6: the caller joins the event. A join takes effect at once (REQ-E017), and the page stays on
 * the event (REQ-E071). The page and the room list are read again after a join and after a 404.
 */
export function useJoinEvent(roomId: number, eventId: number) {
  const client = useQueryClient();
  return useMutation<EventJoin, Error, void>({
    mutationFn: async () => unwrap(await joinEvent(roomId, eventId)),
    onSuccess: async () => {
      await refreshEventAndList(client, roomId, eventId);
    },
    onError: async (error) => {
      if (failureOf(error) === 'not_found') await refreshEventAndList(client, roomId, eventId);
    },
    gcTime: 0,
  });
}
