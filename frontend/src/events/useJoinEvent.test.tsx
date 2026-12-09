import { QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it } from 'vitest';
import { createQueryClient } from '../app/queryClient';
import { errorReply, stubApi } from '../test/api';
import { jsonResponse } from '../test/fetch';
import { failureOf } from './failures';
import { useEvent, useEventsList } from './queries';
import { useJoinEvent } from './useJoinEvent';

const PAGE = {
  id: 21,
  roomId: 3,
  name: 'Padel',
  startsAt: '2026-12-07T14:30:00Z',
  maximumUsers: 4,
  participantCount: 1,
  type: null,
  teamSize: null,
  isCreator: false,
  isParticipant: false,
  viewerRemoved: false,
  participants: [],
  latestDraw: null,
  result: null,
};
const EVENT_URL = 'GET /api/v1/rooms/3/events/21';
const LIST_URL = 'GET /api/v1/rooms/3/events';
const JOIN_URL = 'POST /api/v1/rooms/3/events/21/join';

function makeWrapper(entry: string) {
  const client = createQueryClient();
  return function Wrapper({ children }: { children: ReactNode }) {
    return (
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={[entry]}>{children}</MemoryRouter>
      </QueryClientProvider>
    );
  };
}

describe('useJoinEvent (EV6)', () => {
  it('joins the event, then reads the event page and the room list again', async () => {
    const api = stubApi({
      [EVENT_URL]: [
        () => jsonResponse(200, PAGE),
        () => jsonResponse(200, { ...PAGE, isParticipant: true, participantCount: 2 }),
      ],
      [LIST_URL]: [() => jsonResponse(200, { events: [] }), () => jsonResponse(200, { events: [] })],
      [JOIN_URL]: () => jsonResponse(200, { eventId: 21, name: 'Padel', joined: true }),
    });
    const { result } = renderHook(
      () => ({ join: useJoinEvent(3, 21), event: useEvent(3, 21), list: useEventsList(3) }),
      { wrapper: makeWrapper('/rooms/3/events/21') },
    );
    await waitFor(() => expect(result.current.event.isSuccess).toBe(true));
    await waitFor(() => expect(result.current.list.isSuccess).toBe(true));

    act(() => {
      result.current.join.mutate();
    });

    await waitFor(() => expect(result.current.join.isSuccess).toBe(true));
    await waitFor(() => expect(api.count(EVENT_URL)).toBe(2));
    expect(api.count(LIST_URL)).toBe(2);
    expect(api.count(JOIN_URL)).toBe(1);
  });

  it('reports a full event with its failure', async () => {
    stubApi({ [EVENT_URL]: () => jsonResponse(200, PAGE), [JOIN_URL]: errorReply(409, 'event_full') });
    const { result } = renderHook(() => useJoinEvent(3, 21), { wrapper: makeWrapper('/rooms/3/events/21') });

    act(() => {
      result.current.mutate();
    });

    await waitFor(() => expect(result.current.isError).toBe(true));
    expect(failureOf(result.current.error)).toBe('event_full');
  });

  it('reads the event page again when the join is refused as not found', async () => {
    const api = stubApi({
      [EVENT_URL]: () => jsonResponse(200, PAGE),
      [JOIN_URL]: errorReply(404, 'not_found'),
    });
    const { result } = renderHook(() => ({ join: useJoinEvent(3, 21), event: useEvent(3, 21) }), {
      wrapper: makeWrapper('/rooms/3/events/21'),
    });
    await waitFor(() => expect(result.current.event.isSuccess).toBe(true));

    act(() => {
      result.current.join.mutate();
    });

    await waitFor(() => expect(api.count(EVENT_URL)).toBe(2));
    expect(failureOf(result.current.join.error)).toBe('not_found');
  });
});
