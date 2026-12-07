import { useMutation, useQueryClient } from '@tanstack/react-query';
import { unwrap } from '../api/client';
import { updateEvent, type EventChanges, type EventRecord } from './api';
import { failureOf } from './failures';
import { refreshEventAndList } from './queries';

/**
 * EV4: the creator changes the given fields (REQ-E033 to REQ-E036), and the team size of a
 * football match (REQ-T019); never the type (REQ-T051). The page is read again after a change, and
 * after a 404, so it shows the event as the server now has it.
 */
export function useUpdateEvent(roomId: number, eventId: number) {
  const client = useQueryClient();
  return useMutation<EventRecord, Error, EventChanges>({
    mutationFn: async (changes) => unwrap(await updateEvent(roomId, eventId, changes)),
    onSuccess: async () => {
      await refreshEventAndList(client, roomId, eventId);
    },
    onError: async (error) => {
      if (failureOf(error) === 'not_found') await refreshEventAndList(client, roomId, eventId);
    },
    gcTime: 0,
  });
}
