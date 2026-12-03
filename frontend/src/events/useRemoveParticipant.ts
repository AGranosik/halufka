import { useMutation, useQueryClient } from '@tanstack/react-query';
import { unwrap } from '../api/client';
import { removeParticipant } from './api';
import { failureOf } from './failures';
import { refreshEventAndList } from './queries';

/**
 * EV8: the creator removes a participant (REQ-E026). The page is read again after a removal, and
 * after a 404 (the target is no longer in the event, REQ-E065), so the notice can be shown.
 */
export function useRemoveParticipant(roomId: number, eventId: number) {
  const client = useQueryClient();
  return useMutation<void, Error, number>({
    mutationFn: async (userId) => unwrap(await removeParticipant(roomId, eventId, userId)),
    onSuccess: async () => {
      await refreshEventAndList(client, roomId, eventId);
    },
    onError: async (error) => {
      if (failureOf(error) === 'not_found') await refreshEventAndList(client, roomId, eventId);
    },
    gcTime: 0,
  });
}
