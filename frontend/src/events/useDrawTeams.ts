import { useMutation, useQueryClient } from '@tanstack/react-query';
import { unwrap } from '../api/client';
import { drawTeams, type TeamDraw } from './api';
import { failureOf } from './failures';
import { refreshEvent, refreshEventAndList } from './queries';

/**
 * EV9: the event creator draws two teams from the selected user IDs (REQ-T020 to REQ-T022). The
 * event page is read again after a draw, so it shows the new latest draw. A 409
 * selected_not_participant reads the page again, so the participant list is current (REQ-T021,
 * spec section 5); so does a 400, so the dialog can tell a changed team size (event-types handoff
 * U4); so does a 409 result_declared, so the page shows the result that was declared after it was
 * read, and "Draw again" disabled (match-results REQ-M022). A 404 reads the page and the room list
 * again (the event or the membership is gone), as the other event changes do. Each read is done
 * before the mutation reports its result. 403 and 409 not_football_match read nothing again: the
 * dialog reads the page when it closes (U11, F11).
 * A double submit is not de-duplicated by the server (REQ-T056): the dialog keeps its button
 * disabled while the request is pending (REQ-T044).
 */
export function useDrawTeams(roomId: number, eventId: number) {
  const client = useQueryClient();
  return useMutation<TeamDraw, Error, readonly number[]>({
    mutationFn: async (userIds) => unwrap(await drawTeams(roomId, eventId, userIds)),
    onSuccess: async () => {
      await refreshEvent(client, roomId, eventId);
    },
    onError: async (error) => {
      const failure = failureOf(error);
      if (failure === 'not_found') await refreshEventAndList(client, roomId, eventId);
      else if (failure === 'selected_not_participant' || failure === 'validation' || failure === 'result_declared') {
        await refreshEvent(client, roomId, eventId);
      }
    },
    gcTime: 0,
  });
}
