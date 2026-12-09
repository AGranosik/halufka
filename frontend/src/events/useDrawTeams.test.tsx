import { QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it } from 'vitest';
import { createQueryClient } from '../app/queryClient';
import { errorReply, heldReply, stubApi } from '../test/api';
import { jsonResponse } from '../test/fetch';
import { failureOf } from './failures';
import { useEvent, useEventsList } from './queries';
import { useDrawTeams } from './useDrawTeams';

const DRAW = {
  id: 12,
  drawnAt: '2026-12-05T18:04:05Z',
  teams: [
    { team: 'A', members: [{ userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', inEvent: true }] },
    { team: 'B', members: [{ userId: 9, login: 'ben.carter', name: 'Ben', surname: 'Carter', inEvent: true }] },
  ],
};
const PAGE = {
  id: 21,
  roomId: 3,
  name: 'Five a side',
  startsAt: '2026-12-07T14:30:00Z',
  maximumUsers: 4,
  participantCount: 2,
  type: 'football_match',
  teamSize: 2,
  isCreator: true,
  isParticipant: true,
  viewerRemoved: false,
  participants: [
    { userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', isCreator: true },
    { userId: 9, login: 'ben.carter', name: 'Ben', surname: 'Carter', isCreator: false },
  ],
  latestDraw: null,
  result: null,
};
/** A current result of DRAW (REQ-M070): it names the latest draw. */
const RESULT = { id: 40, drawId: 12, winningTeam: 'A', declaredAt: '2026-12-05T18:20:31Z' };
const EVENT_URL = 'GET /api/v1/rooms/3/events/21';
const LIST_URL = 'GET /api/v1/rooms/3/events';
const DRAW_URL = 'POST /api/v1/rooms/3/events/21/draws';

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

/** The hook next to the event page and the room's list, both read once before the draw. */
async function renderDraw(routes: Parameters<typeof stubApi>[0]) {
  const api = stubApi({
    [EVENT_URL]: [() => jsonResponse(200, PAGE), () => jsonResponse(200, { ...PAGE, latestDraw: DRAW })],
    [LIST_URL]: () => jsonResponse(200, { events: [] }),
    ...routes,
  });
  const hook = renderHook(() => ({ draw: useDrawTeams(3, 21), event: useEvent(3, 21), list: useEventsList(3) }), {
    wrapper: makeWrapper('/rooms/3/events/21'),
  });
  await waitFor(() => expect(hook.result.current.event.isSuccess).toBe(true));
  await waitFor(() => expect(hook.result.current.list.isSuccess).toBe(true));
  return { api, result: hook.result };
}

describe('useDrawTeams (EV9)', () => {
  it('sends the selected user IDs, returns the draw, and reads the event page again', async () => {
    const { api, result } = await renderDraw({ [DRAW_URL]: () => jsonResponse(201, DRAW) });

    act(() => {
      result.current.draw.mutate([7, 9]);
    });

    await waitFor(() => expect(result.current.draw.isSuccess).toBe(true));
    expect(result.current.draw.data).toEqual(DRAW);
    expect(api.bodies(DRAW_URL)).toEqual([{ userIds: [7, 9] }]);
    await waitFor(() => expect(result.current.event.data?.latestDraw).toEqual(DRAW));
    expect(api.count(EVENT_URL)).toBe(2);
    expect(api.count(LIST_URL)).toBe(1);
  });

  it('is pending until the answer arrives, so the dialog can keep its button disabled (REQ-T044)', async () => {
    const held = heldReply(() => jsonResponse(201, DRAW));
    const { api, result } = await renderDraw({ [DRAW_URL]: held.handler });

    act(() => {
      result.current.draw.mutate([7, 9]);
    });
    await waitFor(() => expect(result.current.draw.isPending).toBe(true));

    act(() => {
      held.release();
    });
    await waitFor(() => expect(result.current.draw.isSuccess).toBe(true));
    expect(api.count(DRAW_URL)).toBe(1);
  });

  it('reads the event page again when a selected person is no longer a participant (REQ-T021)', async () => {
    const { api, result } = await renderDraw({ [DRAW_URL]: errorReply(409, 'selected_not_participant') });

    act(() => {
      result.current.draw.mutate([7, 9]);
    });

    await waitFor(() => expect(result.current.draw.isError).toBe(true));
    expect(failureOf(result.current.draw.error)).toBe('selected_not_participant');
    await waitFor(() => expect(api.count(EVENT_URL)).toBe(2));
  });

  it('reads the event page and the room list again after a 404 (the event or the membership is gone)', async () => {
    const { api, result } = await renderDraw({ [DRAW_URL]: errorReply(404, 'not_found') });

    act(() => {
      result.current.draw.mutate([7, 9]);
    });

    await waitFor(() => expect(result.current.draw.isError).toBe(true));
    expect(failureOf(result.current.draw.error)).toBe('not_found');
    await waitFor(() => expect(api.count(EVENT_URL)).toBe(2));
    await waitFor(() => expect(api.count(LIST_URL)).toBe(2));
  });

  it('reads the event page again after a 400, so the dialog can tell whether the team size changed (U4)', async () => {
    const changed = { ...PAGE, teamSize: 4, maximumUsers: 6 };
    const { api, result } = await renderDraw({
      [EVENT_URL]: [() => jsonResponse(200, PAGE), () => jsonResponse(200, changed)],
      [DRAW_URL]: errorReply(400, 'validation_failed'),
    });

    act(() => {
      result.current.draw.mutate([7, 9]);
    });

    await waitFor(() => expect(result.current.draw.isError).toBe(true));
    expect(failureOf(result.current.draw.error)).toBe('validation');
    // The error is reported only after the read: the page already has the new team size.
    expect(api.count(EVENT_URL)).toBe(2);
    expect(result.current.event.data?.teamSize).toBe(4);
    expect(api.count(LIST_URL)).toBe(1);
  });

  it('reads the event page again after 409 result_declared, before it reports the refusal, so the page shows the result (REQ-M022)', async () => {
    const drawn = { ...PAGE, latestDraw: DRAW };
    const decided = { ...drawn, result: RESULT };
    const { api, result } = await renderDraw({
      [EVENT_URL]: [() => jsonResponse(200, drawn), () => jsonResponse(200, decided)],
      [DRAW_URL]: errorReply(409, 'result_declared'),
    });

    act(() => {
      result.current.draw.mutate([7, 9]);
    });

    await waitFor(() => expect(result.current.draw.isError).toBe(true));
    expect(failureOf(result.current.draw.error)).toBe('result_declared');
    expect(api.count(EVENT_URL)).toBe(2);
    expect(result.current.event.data?.result).toEqual(RESULT);
    expect(api.count(LIST_URL)).toBe(1);
  });

  it.each([
    [403, 'not_creator', 'not_creator'],
    [409, 'not_football_match', 'not_football_match'],
  ])('does not read the event again after HTTP %i %s (the dialog reads it when it closes)', async (status, code, failure) => {
    const { api, result } = await renderDraw({ [DRAW_URL]: errorReply(status, code) });

    act(() => {
      result.current.draw.mutate([7, 9]);
    });

    await waitFor(() => expect(result.current.draw.isError).toBe(true));
    expect(failureOf(result.current.draw.error)).toBe(failure);
    expect(api.count(EVENT_URL)).toBe(1);
    expect(api.count(LIST_URL)).toBe(1);
  });
});
