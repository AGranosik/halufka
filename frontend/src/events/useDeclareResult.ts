import { useMutation, useQueryClient } from '@tanstack/react-query';
import { unwrap } from '../api/client';
import { declareResult, type MatchResult, type ResultRequest } from './api';
import { failureOf } from './failures';
import { refreshEvent, refreshEventAndList, refreshPoints } from './queries';

/**
 * EV10: the event creator declares, changes or clears the result of a football match (REQ-M071);
 * the answer is the current result, or null after a clear. After a save the event page and the
 * room's points are read again, so the page shows the badge and the points their new total
 * (REQ-M044). The room's event list shows no result (REQ-M065) and is not read again.
 *
 * A refusal that means the page is out of date reads the event page again: 409 event_not_finished
 * (the time on the server, or another clock, section 5), no_draw and draw_not_latest (the latest
 * draw, REQ-M021). A 404 reads the page and the room list again (the event or the membership is
 * gone), as the other event changes do. Each read is done before the mutation reports its result.
 * 403, 409 not_football_match, 400 and the other failures read nothing again.
 */
export function useDeclareResult(roomId: number, eventId: number) {
  const client = useQueryClient();
  return useMutation<MatchResult | null, Error, ResultRequest>({
    mutationFn: async (request) => unwrap(await declareResult(roomId, eventId, request)),
    onSuccess: async () => {
      await Promise.all([refreshEvent(client, roomId, eventId), refreshPoints(client, roomId)]);
    },
    onError: async (error) => {
      const failure = failureOf(error);
      if (failure === 'not_found') await refreshEventAndList(client, roomId, eventId);
      else if (failure === 'event_not_finished' || failure === 'no_draw' || failure === 'draw_not_latest') {
        await refreshEvent(client, roomId, eventId);
      }
    },
    gcTime: 0,
  });
}
