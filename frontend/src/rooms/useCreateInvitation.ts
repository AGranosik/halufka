import { useMutation, useQueryClient } from '@tanstack/react-query';
import { unwrap } from '../api/client';
import { createInvitation, type RoomInvitation } from './api';
import { failureOf } from './failures';
import { refreshRoom } from './queries';

/**
 * R8: the creator creates a link, or replaces the active one (REQ-R014, REQ-R015). The answer is
 * the only time the link is sent (REQ-R055): the caller shows it in the dialog and keeps nothing.
 * The room is read again so the page shows the new expiry, never the link.
 */
export function useCreateInvitation(roomId: number) {
  const client = useQueryClient();
  return useMutation<RoomInvitation, Error, void>({
    mutationFn: async () => unwrap(await createInvitation(roomId)),
    onSuccess: async () => {
      await refreshRoom(client, roomId);
    },
    onError: async (error) => {
      if (failureOf(error) === 'not_found') await refreshRoom(client, roomId);
    },
    gcTime: 0,
  });
}
