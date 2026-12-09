import { QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { MemoryRouter, useLocation } from 'react-router';
import { describe, expect, it } from 'vitest';
import { createQueryClient } from '../app/queryClient';
import { errorReply, stubApi } from '../test/api';
import { jsonResponse } from '../test/fetch';
import { failureOf } from './failures';
import { useEvent } from './queries';
import { useLeaveEvent } from './useLeaveEvent';

const PAGE = {
  id: 21,
  roomId: 3,
  name: 'Padel',
  startsAt: '2026-12-07T14:30:00Z',
  maximumUsers: 4,
  participantCount: 2,
  type: null,
  teamSize: null,
  isCreator: false,
  isParticipant: true,
  viewerRemoved: false,
  participants: [],
  latestDraw: null,
  result: null,
};
const EVENT_URL = 'GET /api/v1/rooms/3/events/21';
const LEAVE_URL = 'POST /api/v1/rooms/3/events/21/leave';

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

describe('useLeaveEvent (EV7)', () => {
  it('leaves the event, stays on its page and reads the page again', async () => {
    const api = stubApi({
      [EVENT_URL]: [() => jsonResponse(200, PAGE), () => jsonResponse(200, { ...PAGE, isParticipant: false })],
      [LEAVE_URL]: () => new Response(null, { status: 204 }),
    });
    const { result } = renderHook(() => ({ leave: useLeaveEvent(3, 21), event: useEvent(3, 21), location: useLocation() }), {
      wrapper: makeWrapper('/rooms/3/events/21'),
    });
    await waitFor(() => expect(result.current.event.isSuccess).toBe(true));

    act(() => {
      result.current.leave.mutate();
    });

    await waitFor(() => expect(result.current.leave.isSuccess).toBe(true));
    await waitFor(() => expect(api.count(EVENT_URL)).toBe(2));
    expect(result.current.location.pathname).toBe('/rooms/3/events/21');
  });

  it('shows the refusal of the creator, who cannot leave', async () => {
    stubApi({ [EVENT_URL]: () => jsonResponse(200, PAGE), [LEAVE_URL]: errorReply(409, 'creator_cannot_leave') });
    const { result } = renderHook(() => useLeaveEvent(3, 21), { wrapper: makeWrapper('/rooms/3/events/21') });

    act(() => {
      result.current.mutate();
    });

    await waitFor(() => expect(result.current.isError).toBe(true));
    expect(failureOf(result.current.error)).toBe('creator_cannot_leave');
  });
});
