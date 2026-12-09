import { QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it } from 'vitest';
import { createQueryClient } from '../app/queryClient';
import { errorReply, stubApi } from '../test/api';
import { jsonResponse } from '../test/fetch';
import { failureOf } from './failures';
import { useEvent } from './queries';
import { useRemoveParticipant } from './useRemoveParticipant';

const PAGE = {
  id: 21,
  roomId: 3,
  name: 'Padel',
  startsAt: '2026-12-07T14:30:00Z',
  maximumUsers: 4,
  participantCount: 2,
  type: null,
  teamSize: null,
  isCreator: true,
  isParticipant: true,
  viewerRemoved: false,
  participants: [],
  latestDraw: null,
  result: null,
};
const EVENT_URL = 'GET /api/v1/rooms/3/events/21';
const REMOVE_URL = 'DELETE /api/v1/rooms/3/events/21/participants/7';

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

describe('useRemoveParticipant (EV8)', () => {
  it('removes the participant and reads the event page again', async () => {
    const api = stubApi({
      [EVENT_URL]: [() => jsonResponse(200, PAGE), () => jsonResponse(200, { ...PAGE, participantCount: 1 })],
      [REMOVE_URL]: () => new Response(null, { status: 204 }),
    });
    const { result } = renderHook(() => ({ remove: useRemoveParticipant(3, 21), event: useEvent(3, 21) }), {
      wrapper: makeWrapper('/rooms/3/events/21'),
    });
    await waitFor(() => expect(result.current.event.isSuccess).toBe(true));

    act(() => {
      result.current.remove.mutate(7);
    });

    await waitFor(() => expect(result.current.remove.isSuccess).toBe(true));
    await waitFor(() => expect(api.count(EVENT_URL)).toBe(2));
    expect(api.count(REMOVE_URL)).toBe(1);
  });

  it('reads the event page again when the target is no longer in the event', async () => {
    const api = stubApi({
      [EVENT_URL]: () => jsonResponse(200, PAGE),
      [REMOVE_URL]: errorReply(404, 'not_found'),
    });
    const { result } = renderHook(() => ({ remove: useRemoveParticipant(3, 21), event: useEvent(3, 21) }), {
      wrapper: makeWrapper('/rooms/3/events/21'),
    });
    await waitFor(() => expect(result.current.event.isSuccess).toBe(true));

    act(() => {
      result.current.remove.mutate(7);
    });

    await waitFor(() => expect(result.current.remove.isError).toBe(true));
    expect(failureOf(result.current.remove.error)).toBe('not_found');
    await waitFor(() => expect(api.count(EVENT_URL)).toBe(2));
  });
});
