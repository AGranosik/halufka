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
  result: null,
};
const EVENT_URL = 'GET /api/v1/rooms/3/events/21';
const LIST_URL = 'GET /api/v1/rooms/3/events';
const PATCH_URL = 'PATCH /api/v1/rooms/3/events/21';

/** A football match with a draw; its result names that draw (REQ-M070). */
const DRAW = {
  id: 12,
  drawnAt: '2026-12-05T18:04:05Z',
  teams: [
    { team: 'A', members: [{ userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', inEvent: true }] },
    { team: 'B', members: [{ userId: 9, login: 'ben.carter', name: 'Ben', surname: 'Carter', inEvent: true }] },
  ],
};
const MATCH = { ...PAGE, type: 'football_match', teamSize: 2, participantCount: 2, latestDraw: DRAW };
const RESULT = { id: 40, drawId: 12, winningTeam: 'B', declaredAt: '2026-12-05T18:20:31Z' };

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

  it('reads the event page again after 409 result_declared, before it reports the refusal, so the page shows the result (REQ-M023)', async () => {
    const decided = { ...MATCH, result: RESULT };
    const api = stubApi({
      [EVENT_URL]: [() => jsonResponse(200, MATCH), () => jsonResponse(200, decided)],
      [LIST_URL]: () => jsonResponse(200, { events: [] }),
      [PATCH_URL]: errorReply(409, 'result_declared'),
    });
    const { result } = renderHook(
      () => ({ update: useUpdateEvent(3, 21), event: useEvent(3, 21), list: useEventsList(3) }),
      { wrapper: makeWrapper('/rooms/3/events/21') },
    );
    await waitFor(() => expect(result.current.event.isSuccess).toBe(true));
    await waitFor(() => expect(result.current.list.isSuccess).toBe(true));

    act(() => {
      result.current.update.mutate({ name: 'Five a side', startsAt: '2026-12-08T14:30:00Z' });
    });

    await waitFor(() => expect(result.current.update.isError).toBe(true));
    expect(failureOf(result.current.update.error)).toBe('result_declared');
    expect(api.count(EVENT_URL)).toBe(2);
    expect(result.current.event.data?.result).toEqual(RESULT);
    // Nothing changed (REQ-M023): the room's event list is not read again.
    expect(api.count(LIST_URL)).toBe(1);
  });
});
