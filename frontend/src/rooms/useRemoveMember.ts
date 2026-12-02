import { useMutation, useQueryClient } from '@tanstack/react-query';
import { unwrap } from '../api/client';
import { removeMember } from './api';
import { failureOf } from './failures';
import { refreshRoom } from './queries';

/**
 * R7: the creator removes a member (REQ-R031, REQ-R052). The room is read again, so the list drops
 * the member and keeps the order the API sends (no re-sort, REQ-R010). A 404 reads the room again.
 */
export function useRemoveMember(roomId: number) {
  const client = useQueryClient();
  return useMutation<void, Error, number>({
    mutationFn: async (userId) => unwrap(await removeMember(roomId, userId)),
    onSuccess: async () => {
      await refreshRoom(client, roomId);
    },
    onError: async (error) => {
      if (failureOf(error) === 'not_found') await refreshRoom(client, roomId);
    },
    gcTime: 0,
  });
}
