import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from 'react-router';
import { unwrap } from '../api/client';
import { eventPath } from '../app/paths';
import { createEvent, type EventDraft, type EventRecord } from './api';
import { createdEventState } from './eventNotice';
import { failureOf, type EventFailure } from './failures';
import { refreshEventsList } from './queries';

/**
 * EV1: creates the event and opens its page (REQ-E071). The form stays busy until the page is
 * left, so a second press cannot create a second event (REQ-E073). The draft is an event with no
 * type, or a football match with its team size (REQ-T010, REQ-T015).
 */
export function useCreateEvent(roomId: number) {
  const client = useQueryClient();
  const navigate = useNavigate();
  const mutation = useMutation<EventRecord, Error, EventDraft>({
    mutationFn: async (draft) => unwrap(await createEvent(roomId, draft)),
    onSuccess: async () => {
      await refreshEventsList(client, roomId);
    },
    gcTime: 0,
  });

  const failure: EventFailure | null = mutation.isError ? failureOf(mutation.error) : null;
  return {
    create: (draft: EventDraft): void => {
      mutation.mutate(draft, {
        onSuccess: (event) => void navigate(eventPath(roomId, event.id), { state: createdEventState() }),
      });
    },
    busy: mutation.isPending || mutation.isSuccess,
    failure,
    reset: mutation.reset,
  };
}
