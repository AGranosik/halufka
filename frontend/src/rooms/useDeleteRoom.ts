import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from 'react-router';
import { unwrap } from '../api/client';
import { PATHS } from '../app/paths';
import { deleteRoom } from './api';
import { failureOf } from './failures';
import { refreshRoom, refreshRoomsList } from './queries';

/**
 * R5: the creator deletes the room (a soft delete, REQ-R030, REQ-R051). On success the rooms list
 * opens (REQ-R059). The room is then "not available" for everyone (REQ-R048).
 */
export function useDeleteRoom(roomId: number) {
  const client = useQueryClient();
  const navigate = useNavigate();
  return useMutation<void, Error, void>({
    mutationFn: async () => unwrap(await deleteRoom(roomId)),
    onSuccess: async () => {
      await refreshRoomsList(client);
      void navigate(PATHS.rooms);
    },
    onError: async (error) => {
      if (failureOf(error) === 'not_found') await refreshRoom(client, roomId);
    },
    gcTime: 0,
  });
}
