import { useMutation, useQueryClient } from '@tanstack/react-query';
import { unwrap } from '../api/client';
import { renameRoom, type RoomSummary } from './api';
import { failureOf } from './failures';
import { refreshRoom, refreshRoomsList } from './queries';

/**
 * R4: the creator renames the room (REQ-R029). The room and the list are read again after the
 * change. A 404 reads the room again, which then shows "not available" if the room is gone.
 */
export function useRenameRoom(roomId: number) {
  const client = useQueryClient();
  return useMutation<RoomSummary, Error, string>({
    mutationFn: async (name) => unwrap(await renameRoom(roomId, name)),
    onSuccess: async () => {
      await Promise.all([refreshRoom(client, roomId), refreshRoomsList(client)]);
    },
    onError: async (error) => {
      if (failureOf(error) === 'not_found') await refreshRoom(client, roomId);
    },
    gcTime: 0,
  });
}
