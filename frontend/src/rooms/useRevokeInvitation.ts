import { useMutation, useQueryClient } from '@tanstack/react-query';
import { unwrap } from '../api/client';
import { revokeInvitation } from './api';
import { failureOf } from './failures';
import { refreshRoom } from './queries';

/**
 * R9: the creator turns off the active link (REQ-R013, REQ-R058). With no active link the answer is
 * the same (REQ-R071), so a second press is harmless. The room is read again.
 */
export function useRevokeInvitation(roomId: number) {
  const client = useQueryClient();
  return useMutation<void, Error, void>({
    mutationFn: async () => unwrap(await revokeInvitation(roomId)),
    onSuccess: async () => {
      await refreshRoom(client, roomId);
    },
    onError: async (error) => {
      if (failureOf(error) === 'not_found') await refreshRoom(client, roomId);
    },
    gcTime: 0,
  });
}
