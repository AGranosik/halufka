import { useMutation } from '@tanstack/react-query';
import { useNavigate } from 'react-router';
import { unwrap } from '../api/client';
import { roomPath } from '../app/paths';
import { createRoom, type RoomSummary } from './api';
import { failureOf, type Failure } from './failures';

/**
 * R1: creates the room and opens its page (REQ-R059). The form stays disabled until the page
 * is left, so a second press cannot create a second room on screen (REQ-R064).
 */
export function useCreateRoom() {
  const navigate = useNavigate();
  const mutation = useMutation<RoomSummary, Error, string>({
    mutationFn: async (name) => unwrap(await createRoom(name)),
    gcTime: 0,
  });

  const failure: Failure | null = mutation.isError ? failureOf(mutation.error) : null;
  return {
    create: (name: string): void => {
      mutation.mutate(name, { onSuccess: (room) => void navigate(roomPath(room.id)) });
    },
    busy: mutation.isPending || mutation.isSuccess,
    failure,
    reset: mutation.reset,
  };
}
