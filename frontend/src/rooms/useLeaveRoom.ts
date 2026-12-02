import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from 'react-router';
import { unwrap } from '../api/client';
import { PATHS } from '../app/paths';
import { leaveRoom } from './api';
import { failureOf } from './failures';
import { refreshRoom, refreshRoomsList } from './queries';

/**
 * R6: a member who is not the creator leaves the room (REQ-R027). On success the rooms list opens
 * without the room (REQ-R059). A 404 means the membership has ended: the room page then says so.
 */
export function useLeaveRoom(roomId: number) {
  const client = useQueryClient();
  const navigate = useNavigate();
  return useMutation<void, Error, void>({
    mutationFn: async () => unwrap(await leaveRoom(roomId)),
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
