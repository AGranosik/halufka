import { QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { MemoryRouter, useLocation } from 'react-router';
import { describe, expect, it } from 'vitest';
import { createQueryClient } from '../app/queryClient';
import { errorReply, stubApi } from '../test/api';
import type { EventPage } from './api';
import { failureOf } from './failures';
import { eventKey } from './queries';
import { useDeleteEvent } from './useDeleteEvent';

const DELETE_URL = 'DELETE /api/v1/rooms/3/events/21';

const EVENT: EventPage = {
  id: 21,
  roomId: 3,
  name: 'Quiz night',
  startsAt: '2026-12-07T14:30:00Z',
  maximumUsers: 4,
  participantCount: 1,
  type: null,
  teamSize: null,
  isCreator: true,
  isParticipant: true,
  viewerRemoved: false,
  participants: [],
  latestDraw: null,
  result: null,
};

function makeWrapper(entry: string, client = createQueryClient()) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return (
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={[entry]}>{children}</MemoryRouter>
      </QueryClientProvider>
    );
  };
}

describe('useDeleteEvent (EV5)', () => {
  it('deletes the event and opens the room page, with the state that names the deleted event', async () => {
    const api = stubApi({ [DELETE_URL]: () => new Response(null, { status: 204 }) });
    const client = createQueryClient();
    client.setQueryData<EventPage>(eventKey(3, 21), EVENT);
    const { result } = renderHook(() => ({ remove: useDeleteEvent(3, 21), location: useLocation() }), {
      wrapper: makeWrapper('/rooms/3/events/21', client),
    });

    act(() => {
      result.current.remove.mutate();
    });

    await waitFor(() => expect(result.current.location.pathname).toBe('/rooms/3'));
    expect(result.current.location.state).toEqual({ deletedEvent: 'Quiz night' });
    expect(api.count(DELETE_URL)).toBe(1);
  });

  it('opens the room page with no state when the event is not in the cache, so no name is shown', async () => {
    stubApi({ [DELETE_URL]: () => new Response(null, { status: 204 }) });
    const { result } = renderHook(() => ({ remove: useDeleteEvent(3, 21), location: useLocation() }), {
      wrapper: makeWrapper('/rooms/3/events/21'),
    });

    act(() => {
      result.current.remove.mutate();
    });

    await waitFor(() => expect(result.current.location.pathname).toBe('/rooms/3'));
    expect(result.current.location.state).toBeNull();
  });

  it('stays on the event page and shows the refusal when the caller is not the creator', async () => {
    stubApi({ [DELETE_URL]: errorReply(403, 'not_creator') });
    const { result } = renderHook(() => ({ remove: useDeleteEvent(3, 21), location: useLocation() }), {
      wrapper: makeWrapper('/rooms/3/events/21'),
    });

    act(() => {
      result.current.remove.mutate();
    });

    await waitFor(() => expect(result.current.remove.isError).toBe(true));
    expect(failureOf(result.current.remove.error)).toBe('not_creator');
    expect(result.current.location.pathname).toBe('/rooms/3/events/21');
  });
});
