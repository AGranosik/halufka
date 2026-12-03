import { useMutation, useQueryClient } from '@tanstack/react-query';
import { unwrap } from '../api/client';
import { leaveEvent } from './api';
import { failureOf } from './failures';
import { refreshEventAndList } from './queries';

/**
 * EV7: a participant who is not the creator leaves the event (REQ-E024). The page stays on the
 * event (REQ-E071). The page and the room list are read again after a leave and after a 404.
 */
export function useLeaveEvent(roomId: number, eventId: number) {
  const client = useQueryClient();
  return useMutation<void, Error, void>({
    mutationFn: async () => unwrap(await leaveEvent(roomId, eventId)),
    onSuccess: async () => {
      await refreshEventAndList(client, roomId, eventId);
    },
    onError: async (error) => {
      if (failureOf(error) === 'not_found') await refreshEventAndList(client, roomId, eventId);
    },
    gcTime: 0,
  });
}
