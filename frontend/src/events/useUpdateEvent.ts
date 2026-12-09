import { useMutation, useQueryClient } from '@tanstack/react-query';
import { unwrap } from '../api/client';
import { updateEvent, type EventChanges, type EventRecord } from './api';
import { failureOf } from './failures';
import { refreshEvent, refreshEventAndList } from './queries';

/**
 * EV4: the creator changes the given fields (REQ-E033 to REQ-E036), and the team size of a
 * football match (REQ-T019); never the type (REQ-T051). The page is read again after a change, and
 * after a 404, so it shows the event as the server now has it. A 409 result_declared (a new time
 * while the match has a result, match-results REQ-M023) changed nothing, so only the page is read
 * again, to show the result. Each read is done before the mutation reports its result.
 */
export function useUpdateEvent(roomId: number, eventId: number) {
  const client = useQueryClient();
  return useMutation<EventRecord, Error, EventChanges>({
    mutationFn: async (changes) => unwrap(await updateEvent(roomId, eventId, changes)),
    onSuccess: async () => {
      await refreshEventAndList(client, roomId, eventId);
    },
    onError: async (error) => {
      const failure = failureOf(error);
      if (failure === 'not_found') await refreshEventAndList(client, roomId, eventId);
      else if (failure === 'result_declared') await refreshEvent(client, roomId, eventId);
    },
    gcTime: 0,
  });
}
