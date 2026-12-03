import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from 'react-router';
import { unwrap } from '../api/client';
import { roomPath } from '../app/paths';
import { deleteEvent, type EventPage } from './api';
import { deletedEventState } from './eventNotice';
import { failureOf } from './failures';
import { eventKey, refreshEventAndList, refreshEventsList } from './queries';

/**
 * EV5: the creator deletes the event (REQ-E037, REQ-E038). On success the room page opens
 * (REQ-E071), with the name of the deleted event in its state so the room page can say so. A 404
 * reads the event again, so the page says it is not available.
 */
export function useDeleteEvent(roomId: number, eventId: number) {
  const client = useQueryClient();
  const navigate = useNavigate();
  return useMutation<void, Error, void>({
    mutationFn: async () => unwrap(await deleteEvent(roomId, eventId)),
    onSuccess: async () => {
      // The event page has the event in the cache while it is open. The name is read before the
      // refresh; with no cached event, the room page opens with no notice rather than a wrong name.
      const name = client.getQueryData<EventPage>(eventKey(roomId, eventId))?.name;
      await refreshEventsList(client, roomId);
      void navigate(roomPath(roomId), { state: name === undefined ? null : deletedEventState(name) });
    },
    onError: async (error) => {
      if (failureOf(error) === 'not_found') await refreshEventAndList(client, roomId, eventId);
    },
    gcTime: 0,
  });
}
