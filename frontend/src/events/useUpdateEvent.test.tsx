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
import { useUpdateEvent } from './useUpdateEvent';

const PAGE = {
  id: 21,
  roomId: 3,
  name: 'Padel',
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
};
const EVENT_URL = 'GET /api/v1/rooms/3/events/21';
const PATCH_URL = 'PATCH /api/v1/rooms/3/events/21';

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

describe('useUpdateEvent (EV4)', () => {
  it('sends the changed field and reads the event page again', async () => {
    const api = stubApi({
      [EVENT_URL]: [() => jsonResponse(200, PAGE), () => jsonResponse(200, { ...PAGE, maximumUsers: 5 })],
      [PATCH_URL]: () => jsonResponse(200, { ...PAGE, maximumUsers: 5 }),
    });
    const { result } = renderHook(() => ({ update: useUpdateEvent(3, 21), event: useEvent(3, 21) }), {
      wrapper: makeWrapper('/rooms/3/events/21'),
    });
    await waitFor(() => expect(result.current.event.isSuccess).toBe(true));

    act(() => {
      result.current.update.mutate({ maximumUsers: 5 });
    });

    await waitFor(() => expect(api.count(EVENT_URL)).toBe(2));
    expect(api.bodies(PATCH_URL)).toEqual([{ maximumUsers: 5 }]);
  });

  it('sends the team size of a football match (REQ-T019)', async () => {
    const match = { ...PAGE, type: 'football_match', teamSize: 4 };
    const api = stubApi({
      [EVENT_URL]: [() => jsonResponse(200, match), () => jsonResponse(200, { ...match, teamSize: 2 })],
      [PATCH_URL]: () => jsonResponse(200, { ...match, teamSize: 2 }),
    });
    const { result } = renderHook(() => ({ update: useUpdateEvent(3, 21), event: useEvent(3, 21) }), {
      wrapper: makeWrapper('/rooms/3/events/21'),
    });
    await waitFor(() => expect(result.current.event.isSuccess).toBe(true));

    act(() => {
      result.current.update.mutate({ teamSize: 2 });
    });

    await waitFor(() => expect(result.current.event.data?.teamSize).toBe(2));
    expect(api.bodies(PATCH_URL)).toEqual([{ teamSize: 2 }]);
  });

  it('reads the event page again after a refusal that means the event is gone', async () => {
    const api = stubApi({
      [EVENT_URL]: () => jsonResponse(200, PAGE),
      [PATCH_URL]: errorReply(404, 'not_found'),
    });
    const { result } = renderHook(() => ({ update: useUpdateEvent(3, 21), event: useEvent(3, 21) }), {
      wrapper: makeWrapper('/rooms/3/events/21'),
    });
    await waitFor(() => expect(result.current.event.isSuccess).toBe(true));

    act(() => {
      result.current.update.mutate({ name: 'Padel night' });
    });

    await waitFor(() => expect(result.current.update.isError).toBe(true));
    expect(failureOf(result.current.update.error)).toBe('not_found');
    await waitFor(() => expect(api.count(EVENT_URL)).toBe(2));
  });
});
